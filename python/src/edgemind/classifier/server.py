#!/usr/bin/env python3
"""Classification interface gRPC server.

This module implements the gRPC service for the Reflex and Router classification
stages. It provides ReflexClassify RPC for FastText-based instant classification.

Requirements: 1.1, 1.2
"""

import argparse
import logging
import os
from concurrent import futures
from pathlib import Path

import grpc
import numpy as np
import yaml

from edgemind.classifier.reflex import ReflexClassifier
from edgemind.classifier.router import RouterClassifier

# Try to import generated protobuf stubs
try:
    from edgemind.proto import classifier_pb2, classifier_pb2_grpc
    PROTO_AVAILABLE = True
except ImportError:
    PROTO_AVAILABLE = False
    logger = logging.getLogger(__name__)
    logger.warning("Protobuf stubs not available. Server will not start.")

logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)


class ClassificationInterfaceServicer(classifier_pb2_grpc.ClassificationInterfaceServicer if PROTO_AVAILABLE else object):
    """Classification interface service implementation.
    
    Implements the ClassificationInterface gRPC service defined in classifier.proto.
    Provides fast reflex classification using FastText and semantic routing using
    DistilBERT (to be implemented in Task 7.2).
    """
    
    def __init__(self, config: dict):
        """Initialize the classification servicer.
        
        Args:
            config: Configuration dictionary with model paths
        """
        self.config = config
        
        # Initialize reflex classifier
        reflex_model_path = config.get('models', {}).get('fasttext', {}).get('path')
        if not reflex_model_path:
            raise ValueError("FastText model path not found in configuration")
        
        logger.info(f"Initializing reflex classifier with model: {reflex_model_path}")
        self.reflex_classifier = ReflexClassifier(reflex_model_path)
        
        # Initialize router classifier
        router_model_path = config.get('models', {}).get('distilbert', {}).get('path')
        if router_model_path:
            logger.info(f"Initializing router classifier with model: {router_model_path}")
            use_quantization = config.get('models', {}).get('distilbert', {}).get('quantization') == 'int8'
            self.router_classifier = RouterClassifier(router_model_path, use_quantization=use_quantization)
        else:
            logger.warning("DistilBERT model path not found in configuration, router classifier disabled")
            self.router_classifier = None
        
        logger.info("Classification servicer initialized successfully")
    
    def ReflexClassify(self, request, context):
        """Fast classification using FastText.
        
        Implements the ReflexClassify RPC from classifier.proto. Performs
        instant classification with <10ms latency for strict command patterns.
        
        Args:
            request: TextRequest with text and optional context
            context: gRPC context
            
        Returns:
            ClassificationResponse with intent and confidence
            
        Requirements:
            - 1.1: Classification completes within 10ms
            - 1.2: High confidence (>0.95) enables direct execution
        """
        try:
            # Extract text from request
            text = request.text
            
            if not text:
                logger.warning("Empty text received in ReflexClassify")
                return classifier_pb2.ClassificationResponse(
                    intent="",
                    confidence=0.0
                )
            
            # Perform classification
            result = self.reflex_classifier.classify(text)
            
            # Log classification result
            logger.info(
                f"ReflexClassify: text='{text[:50]}...', "
                f"intent={result.intent}, confidence={result.confidence:.3f}, "
                f"latency={result.latency_ms:.2f}ms"
            )
            
            # Check latency requirement
            if result.latency_ms > 10.0:
                logger.warning(
                    f"Reflex classification exceeded 10ms target: {result.latency_ms:.2f}ms"
                )
            
            # Return response
            return classifier_pb2.ClassificationResponse(
                intent=result.intent or "",
                confidence=result.confidence
            )
            
        except Exception as e:
            logger.error(f"Error in ReflexClassify: {e}", exc_info=True)
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(f"Classification failed: {str(e)}")
            return classifier_pb2.ClassificationResponse(
                intent="",
                confidence=0.0
            )
    
    def RouterClassify(self, request, context):
        """Semantic classification using DistilBERT.
        
        Implements the RouterClassify RPC from classifier.proto. Performs
        semantic intent classification with <200ms latency and produces
        768-dimensional embeddings for Graph-RAG.
        
        Args:
            request: TextRequest with text and optional context
            context: gRPC context
            
        Returns:
            RouterResponse with intent, confidence, and 768-dim embedding
            
        Requirements:
            - 1.3: Classification completes within 200ms
            - 1.4: Determines semantic intent and routes appropriately
            - 3.5: Produces 768-dim embeddings for Graph-RAG
            - 5.1: Extracts entities using DistilBERT
        """
        if self.router_classifier is None:
            logger.error("Router classifier not initialized")
            context.set_code(grpc.StatusCode.UNAVAILABLE)
            context.set_details("Router classifier not available")
            return classifier_pb2.RouterResponse(
                intent="",
                confidence=0.0,
                embedding=[]
            )
        
        try:
            # Extract text from request
            text = request.text
            
            if not text:
                logger.warning("Empty text received in RouterClassify")
                return classifier_pb2.RouterResponse(
                    intent="",
                    confidence=0.0,
                    embedding=[0.0] * 768
                )
            
            # Extract context embedding if provided
            context_embedding = None
            if 'embedding' in request.context:
                try:
                    # Parse context embedding from string
                    import json
                    context_embedding = json.loads(request.context['embedding'])
                    context_embedding = np.array(context_embedding, dtype=np.float32)
                except Exception as e:
                    logger.warning(f"Failed to parse context embedding: {e}")
            
            # Perform classification
            result = self.router_classifier.classify(text, context_embedding)
            
            # Log classification result
            logger.info(
                f"RouterClassify: text='{text[:50]}...', "
                f"intent={result.intent}, confidence={result.confidence:.3f}, "
                f"latency={result.latency_ms:.2f}ms"
            )
            
            # Check latency requirement
            if result.latency_ms > 200.0:
                logger.warning(
                    f"Router classification exceeded 200ms target: {result.latency_ms:.2f}ms"
                )
            
            # Return response with embedding
            return classifier_pb2.RouterResponse(
                intent=result.intent or "",
                confidence=result.confidence,
                embedding=result.embedding.tolist()
            )
            
        except Exception as e:
            logger.error(f"Error in RouterClassify: {e}", exc_info=True)
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(f"Classification failed: {str(e)}")
            return classifier_pb2.RouterResponse(
                intent="",
                confidence=0.0,
                embedding=[0.0] * 768
            )


def load_config(config_path: str) -> dict:
    """Load configuration from YAML file.
    
    Args:
        config_path: Path to configuration file
        
    Returns:
        Configuration dictionary
        
    Raises:
        FileNotFoundError: If config file doesn't exist
        yaml.YAMLError: If config file is invalid
    """
    config_file = Path(config_path)
    if not config_file.exists():
        raise FileNotFoundError(f"Configuration file not found: {config_path}")
    
    with open(config_file, 'r') as f:
        config = yaml.safe_load(f)
    
    return config


def serve(config_path: str, sock_path: str):
    """Start the classification interface gRPC server.
    
    Args:
        config_path: Path to configuration file
        sock_path: Unix socket path for gRPC server
    """
    if not PROTO_AVAILABLE:
        logger.error("Cannot start server: protobuf stubs not available")
        logger.error("Run 'make proto' to generate protobuf files")
        return
    
    # Load configuration
    try:
        config = load_config(config_path)
    except Exception as e:
        logger.error(f"Failed to load configuration: {e}")
        return
    
    # Remove existing socket file if it exists
    if os.path.exists(sock_path):
        os.remove(sock_path)
        logger.info(f"Removed existing socket file: {sock_path}")
    
    # Create gRPC server
    server = grpc.server(
        futures.ThreadPoolExecutor(max_workers=4),
        options=[
            ('grpc.max_send_message_length', 10 * 1024 * 1024),  # 10MB
            ('grpc.max_receive_message_length', 10 * 1024 * 1024),  # 10MB
        ]
    )
    
    # Register classification service
    try:
        servicer = ClassificationInterfaceServicer(config)
        classifier_pb2_grpc.add_ClassificationInterfaceServicer_to_server(
            servicer, server
        )
    except Exception as e:
        logger.error(f"Failed to initialize servicer: {e}")
        return
    
    # Start server
    server.add_insecure_port(f'unix://{sock_path}')
    server.start()
    logger.info(f"Classification interface server listening on {sock_path}")
    logger.info("Press Ctrl+C to stop")
    
    try:
        server.wait_for_termination()
    except KeyboardInterrupt:
        logger.info("Shutting down server...")
        server.stop(grace=5)
        logger.info("Server stopped")


def main():
    """Main entry point."""
    parser = argparse.ArgumentParser(
        description='EdgeMind Classification Interface Server',
        formatter_class=argparse.ArgumentDefaultsHelpFormatter
    )
    parser.add_argument(
        '--config',
        default='config/default.yaml',
        help='Path to configuration file'
    )
    parser.add_argument(
        '--sock',
        default='/tmp/edgemind-classifier.sock',
        help='Unix socket path for gRPC server'
    )
    parser.add_argument(
        '--log-level',
        default='INFO',
        choices=['DEBUG', 'INFO', 'WARNING', 'ERROR'],
        help='Logging level'
    )
    args = parser.parse_args()
    
    # Set log level
    logging.getLogger().setLevel(getattr(logging, args.log_level))
    
    logger.info("=" * 60)
    logger.info("EdgeMind Classification Interface Server")
    logger.info("=" * 60)
    logger.info(f"Configuration: {args.config}")
    logger.info(f"Socket: {args.sock}")
    logger.info(f"Log level: {args.log_level}")
    logger.info("=" * 60)
    
    serve(args.config, args.sock)


if __name__ == '__main__':
    main()
