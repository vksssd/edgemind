#!/usr/bin/env python3
"""Tests for the gRPC classification server.

This module tests the gRPC service implementation for both ReflexClassify
and RouterClassify RPCs.

Requirements: 1.1, 1.3
"""

import os
import tempfile
import time
from concurrent import futures
from pathlib import Path
from unittest.mock import Mock, patch, MagicMock

import grpc
import pytest
import yaml
import numpy as np

from edgemind.classifier.server import ClassificationInterfaceServicer
from edgemind.proto import classifier_pb2, classifier_pb2_grpc


class MockClassificationResult:
    """Mock classification result."""
    def __init__(self, intent, confidence, latency_ms, embedding=None):
        self.intent = intent
        self.confidence = confidence
        self.latency_ms = latency_ms
        self.embedding = embedding if embedding is not None else np.zeros(768, dtype=np.float32)


@pytest.fixture
def test_config():
    """Create a test configuration."""
    config = {
        'models': {
            'fasttext': {
                'path': '/tmp/mock-fasttext.bin'
            },
            'distilbert': {
                'path': 'distilbert-base-uncased',
                'quantization': 'int8'
            }
        }
    }
    return config


@pytest.fixture
def grpc_server(test_config):
    """Create and start a test gRPC server with mocked classifiers."""
    # Mock the classifiers
    with patch('edgemind.classifier.server.ReflexClassifier') as mock_reflex, \
         patch('edgemind.classifier.server.RouterClassifier') as mock_router:
        
        # Configure reflex classifier mock
        mock_reflex_instance = Mock()
        mock_reflex_instance.classify.return_value = MockClassificationResult(
            intent='turn_on_lights',
            confidence=0.98,
            latency_ms=5.2
        )
        mock_reflex.return_value = mock_reflex_instance
        
        # Configure router classifier mock
        mock_router_instance = Mock()
        mock_router_instance.classify.return_value = MockClassificationResult(
            intent='weather_query',
            confidence=0.92,
            latency_ms=150.0,
            embedding=np.random.randn(768).astype(np.float32)
        )
        mock_router.return_value = mock_router_instance
        
        # Create server
        server = grpc.server(
            futures.ThreadPoolExecutor(max_workers=2),
            options=[
                ('grpc.max_send_message_length', 10 * 1024 * 1024),
                ('grpc.max_receive_message_length', 10 * 1024 * 1024),
            ]
        )
        
        # Register servicer
        servicer = ClassificationInterfaceServicer(test_config)
        classifier_pb2_grpc.add_ClassificationInterfaceServicer_to_server(
            servicer, server
        )
        
        # Use a temporary socket file
        with tempfile.NamedTemporaryFile(delete=False, suffix='.sock') as f:
            sock_path = f.name
        
        # Remove the file so gRPC can create it
        os.unlink(sock_path)
        
        # Start server
        server.add_insecure_port(f'unix://{sock_path}')
        server.start()
        
        # Create client channel
        channel = grpc.insecure_channel(f'unix://{sock_path}')
        stub = classifier_pb2_grpc.ClassificationInterfaceStub(channel)
        
        yield stub
        
        # Cleanup
        server.stop(grace=1)
        channel.close()
        if os.path.exists(sock_path):
            os.unlink(sock_path)


class TestReflexClassifyRPC:
    """Tests for ReflexClassify RPC."""
    
    def test_reflex_classify_basic(self, grpc_server):
        """Test basic reflex classification via gRPC."""
        # Create request
        request = classifier_pb2.TextRequest(
            text="turn on the lights"
        )
        
        # Call RPC
        response = grpc_server.ReflexClassify(request)
        
        # Verify response
        assert isinstance(response, classifier_pb2.ClassificationResponse)
        assert response.intent != ""
        assert 0.0 <= response.confidence <= 1.0
    
    def test_reflex_classify_high_confidence(self, grpc_server):
        """Test that strict commands get high confidence."""
        # Create request with a clear command
        request = classifier_pb2.TextRequest(
            text="turn on lights"
        )
        
        # Call RPC
        response = grpc_server.ReflexClassify(request)
        
        # Verify high confidence for strict command
        assert response.confidence > 0.5  # Should be confident
        assert response.intent != ""
    
    def test_reflex_classify_empty_text(self, grpc_server):
        """Test handling of empty text."""
        # Create request with empty text
        request = classifier_pb2.TextRequest(text="")
        
        # Call RPC
        response = grpc_server.ReflexClassify(request)
        
        # Verify response
        assert response.intent == ""
        assert response.confidence == 0.0
    
    def test_reflex_classify_with_context(self, grpc_server):
        """Test classification with context."""
        # Create request with context
        request = classifier_pb2.TextRequest(
            text="turn on the lights",
            context={"user_id": "test_user"}
        )
        
        # Call RPC
        response = grpc_server.ReflexClassify(request)
        
        # Verify response
        assert isinstance(response, classifier_pb2.ClassificationResponse)
        assert response.confidence > 0.0


class TestRouterClassifyRPC:
    """Tests for RouterClassify RPC."""
    
    def test_router_classify_basic(self, grpc_server):
        """Test basic router classification via gRPC."""
        # Create request
        request = classifier_pb2.TextRequest(
            text="What's the weather like today?"
        )
        
        # Call RPC
        response = grpc_server.RouterClassify(request)
        
        # Verify response
        assert isinstance(response, classifier_pb2.RouterResponse)
        assert response.intent != ""
        assert 0.0 <= response.confidence <= 1.0
        assert len(response.embedding) == 768  # DistilBERT embedding dimension
    
    def test_router_classify_embedding_dimension(self, grpc_server):
        """Test that router produces 768-dim embeddings."""
        # Create request
        request = classifier_pb2.TextRequest(
            text="Tell me about the weather"
        )
        
        # Call RPC
        response = grpc_server.RouterClassify(request)
        
        # Verify embedding dimension (Requirement 3.5)
        assert len(response.embedding) == 768
        
        # Verify embedding contains valid values
        assert all(isinstance(x, float) for x in response.embedding)
    
    def test_router_classify_empty_text(self, grpc_server):
        """Test handling of empty text."""
        # Create request with empty text
        request = classifier_pb2.TextRequest(text="")
        
        # Call RPC
        response = grpc_server.RouterClassify(request)
        
        # Verify response
        assert response.intent == ""
        assert response.confidence == 0.0
        assert len(response.embedding) == 768
    
    def test_router_classify_with_context(self, grpc_server):
        """Test classification with context."""
        # Create request with context
        request = classifier_pb2.TextRequest(
            text="What's the weather?",
            context={"user_id": "test_user"}
        )
        
        # Call RPC
        response = grpc_server.RouterClassify(request)
        
        # Verify response
        assert isinstance(response, classifier_pb2.RouterResponse)
        assert response.confidence > 0.0
        assert len(response.embedding) == 768


class TestGRPCServiceIntegration:
    """Integration tests for the gRPC service."""
    
    def test_both_rpcs_available(self, grpc_server):
        """Test that both RPCs are available and functional."""
        # Test ReflexClassify
        reflex_request = classifier_pb2.TextRequest(
            text="turn on lights"
        )
        reflex_response = grpc_server.ReflexClassify(reflex_request)
        assert reflex_response.confidence > 0.0
        
        # Test RouterClassify
        router_request = classifier_pb2.TextRequest(
            text="What's the weather?"
        )
        router_response = grpc_server.RouterClassify(router_request)
        assert router_response.confidence > 0.0
        assert len(router_response.embedding) == 768
    
    def test_concurrent_requests(self, grpc_server):
        """Test handling concurrent requests."""
        import concurrent.futures
        
        def make_reflex_request(text):
            request = classifier_pb2.TextRequest(text=text)
            return grpc_server.ReflexClassify(request)
        
        def make_router_request(text):
            request = classifier_pb2.TextRequest(text=text)
            return grpc_server.RouterClassify(request)
        
        # Make concurrent requests
        with concurrent.futures.ThreadPoolExecutor(max_workers=4) as executor:
            reflex_futures = [
                executor.submit(make_reflex_request, f"turn on lights {i}")
                for i in range(5)
            ]
            router_futures = [
                executor.submit(make_router_request, f"What's the weather {i}?")
                for i in range(5)
            ]
            
            # Wait for all requests to complete
            all_futures = reflex_futures + router_futures
            concurrent.futures.wait(all_futures)
            
            # Verify all requests succeeded
            for future in all_futures:
                response = future.result()
                assert response.confidence >= 0.0


if __name__ == '__main__':
    pytest.main([__file__, '-v'])
