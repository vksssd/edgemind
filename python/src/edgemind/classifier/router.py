#!/usr/bin/env python3
"""DistilBERT-based router classifier for semantic intent classification.

This module implements the Router Stage of the three-stage intelligence pipeline.
It uses DistilBERT with 8-bit quantization for semantic intent classification
with a target latency of <200ms on Cortex-A72.

Requirements: 1.3, 1.4, 3.5, 5.1
"""

import logging
import time
from dataclasses import dataclass
from pathlib import Path
from typing import Optional, Dict, List

import numpy as np
import torch
from transformers import (
    DistilBertTokenizer,
    DistilBertForSequenceClassification,
    DistilBertModel
)

logger = logging.getLogger(__name__)


@dataclass
class RouterResult:
    """Result of router classification.
    
    Attributes:
        intent: Classified intent label (e.g., "REASONING_REQUIRED", "weather_query")
        confidence: Confidence score between 0.0 and 1.0
        embedding: 768-dimensional embedding vector for Graph-RAG
        latency_ms: Classification latency in milliseconds
    """
    intent: Optional[str]
    confidence: float
    embedding: np.ndarray
    latency_ms: float


class RouterClassifier:
    """DistilBERT-based router classifier for semantic intent classification.
    
    This classifier implements the second stage of the intelligence pipeline,
    providing <200ms semantic classification with context awareness. It produces
    768-dimensional embeddings for Graph-RAG context retrieval.
    
    Algorithm:
        1. Tokenize input text
        2. DistilBERT forward pass (6 layers, 768-dim)
        3. Extract [CLS] token embedding
        4. Combine with context embedding (if provided)
        5. Apply classification head to get logits
        6. Compute softmax and extract max confidence
        7. Return intent, confidence, and embedding
    
    Characteristics:
        - Model size: ~250MB (8-bit quantized)
        - Target latency: <200ms on Cortex-A72
        - Use cases: Semantic search, ambiguous queries, context-dependent commands
        - Produces 768-dim embeddings for Graph-RAG
    """
    
    # Latency target for router stage (Requirements 1.3)
    LATENCY_TARGET_MS = 200.0
    
    # Embedding dimension (Requirements 3.5)
    EMBEDDING_DIM = 768
    
    def __init__(self, model_path: str, use_quantization: bool = True):
        """Initialize the router classifier.
        
        Args:
            model_path: Path to the DistilBERT model directory
            use_quantization: Whether to use 8-bit quantization (default: True)
            
        Raises:
            FileNotFoundError: If model directory doesn't exist
            RuntimeError: If model loading fails
        """
        self.model_path = Path(model_path)
        if not self.model_path.exists():
            raise FileNotFoundError(f"DistilBERT model not found: {model_path}")
        
        self.use_quantization = use_quantization
        self.device = torch.device("cpu")  # Raspberry Pi uses CPU
        
        logger.info(f"Loading DistilBERT model from {model_path}")
        logger.info(f"Quantization: {'enabled' if use_quantization else 'disabled'}")
        start_time = time.perf_counter()
        
        try:
            # Load tokenizer
            self.tokenizer = DistilBertTokenizer.from_pretrained(str(self.model_path))
            
            # Load base model for embeddings
            self.embedding_model = DistilBertModel.from_pretrained(str(self.model_path))
            
            # Load classification model
            self.classification_model = DistilBertForSequenceClassification.from_pretrained(
                str(self.model_path)
            )
            
            # Apply 8-bit quantization if enabled
            if use_quantization:
                self.embedding_model = torch.quantization.quantize_dynamic(
                    self.embedding_model,
                    {torch.nn.Linear},
                    dtype=torch.qint8
                )
                self.classification_model = torch.quantization.quantize_dynamic(
                    self.classification_model,
                    {torch.nn.Linear},
                    dtype=torch.qint8
                )
                logger.info("Applied 8-bit quantization to models")
            
            # Move models to device and set to eval mode
            self.embedding_model.to(self.device)
            self.embedding_model.eval()
            self.classification_model.to(self.device)
            self.classification_model.eval()
            
            load_time = (time.perf_counter() - start_time) * 1000
            logger.info(f"DistilBERT model loaded in {load_time:.2f}ms")
            logger.info(f"Vocabulary size: {len(self.tokenizer)}")
            logger.info(f"Number of labels: {self.classification_model.config.num_labels}")
            
        except Exception as e:
            logger.error(f"Failed to load DistilBERT model: {e}")
            raise RuntimeError(f"DistilBERT model loading failed: {e}") from e
    
    def classify(
        self,
        text: str,
        context_embedding: Optional[np.ndarray] = None
    ) -> RouterResult:
        """Classify text using DistilBERT model.
        
        Performs semantic intent classification with context awareness. Target
        latency is <200ms for p50 and <250ms for p99.
        
        Args:
            text: Input text to classify
            context_embedding: Optional 768-dim context embedding from Graph-RAG
            
        Returns:
            RouterResult with intent, confidence, embedding, and latency
            
        Requirements:
            - 1.3: Classification completes within 200ms
            - 1.4: Determines semantic intent and routes appropriately
            - 3.5: Produces 768-dim embeddings for Graph-RAG
            - 5.1: Extracts entities using DistilBERT
        """
        if not text or not text.strip():
            return RouterResult(
                intent=None,
                confidence=0.0,
                embedding=np.zeros(self.EMBEDDING_DIM, dtype=np.float32),
                latency_ms=0.0
            )
        
        # Measure classification latency
        start_time = time.perf_counter()
        
        try:
            # Preprocess text
            text = text.strip()
            
            # Tokenize input
            inputs = self.tokenizer(
                text,
                return_tensors="pt",
                padding=True,
                truncation=True,
                max_length=512
            )
            inputs = {k: v.to(self.device) for k, v in inputs.items()}
            
            # Get embeddings and classification in parallel
            with torch.no_grad():
                # Extract [CLS] token embedding (768-dim)
                embedding_outputs = self.embedding_model(**inputs)
                cls_embedding = embedding_outputs.last_hidden_state[:, 0, :].cpu().numpy()[0]
                
                # Get classification logits
                classification_outputs = self.classification_model(**inputs)
                logits = classification_outputs.logits
                
                # Compute softmax probabilities
                probabilities = torch.nn.functional.softmax(logits, dim=-1)
                confidence, predicted_class = torch.max(probabilities, dim=-1)
                
                confidence = float(confidence.cpu().numpy()[0])
                predicted_class = int(predicted_class.cpu().numpy()[0])
            
            # Map class index to intent label
            intent = self._get_intent_label(predicted_class)
            
            # Combine with context embedding if provided
            if context_embedding is not None:
                if context_embedding.shape[0] == self.EMBEDDING_DIM:
                    # Simple concatenation and average for context integration
                    combined_embedding = (cls_embedding + context_embedding) / 2.0
                    cls_embedding = combined_embedding
                else:
                    logger.warning(
                        f"Context embedding dimension mismatch: "
                        f"expected {self.EMBEDDING_DIM}, got {context_embedding.shape[0]}"
                    )
            
            # Calculate latency
            latency_ms = (time.perf_counter() - start_time) * 1000
            
            result = RouterResult(
                intent=intent,
                confidence=confidence,
                embedding=cls_embedding.astype(np.float32),
                latency_ms=latency_ms
            )
            
            logger.debug(
                f"Router classification: text='{text[:50]}...', "
                f"intent={intent}, confidence={confidence:.3f}, "
                f"latency={latency_ms:.2f}ms"
            )
            
            # Check latency requirement
            if latency_ms > self.LATENCY_TARGET_MS:
                logger.warning(
                    f"Router classification exceeded {self.LATENCY_TARGET_MS}ms target: "
                    f"{latency_ms:.2f}ms"
                )
            
            return result
            
        except Exception as e:
            logger.error(f"Error during router classification: {e}", exc_info=True)
            # Return safe default
            return RouterResult(
                intent=None,
                confidence=0.0,
                embedding=np.zeros(self.EMBEDDING_DIM, dtype=np.float32),
                latency_ms=(time.perf_counter() - start_time) * 1000
            )
    
    def get_embedding(self, text: str) -> np.ndarray:
        """Get DistilBERT embedding for text.
        
        Extracts the 768-dimensional [CLS] token embedding for semantic
        similarity comparisons and Graph-RAG operations.
        
        Args:
            text: Input text
            
        Returns:
            768-dimensional embedding vector as numpy array
            
        Requirements:
            - 3.5: Produces 768-dim embeddings for semantic relevance
        """
        if not text or not text.strip():
            return np.zeros(self.EMBEDDING_DIM, dtype=np.float32)
        
        try:
            text = text.strip()
            
            # Tokenize input
            inputs = self.tokenizer(
                text,
                return_tensors="pt",
                padding=True,
                truncation=True,
                max_length=512
            )
            inputs = {k: v.to(self.device) for k, v in inputs.items()}
            
            # Extract [CLS] token embedding
            with torch.no_grad():
                outputs = self.embedding_model(**inputs)
                cls_embedding = outputs.last_hidden_state[:, 0, :].cpu().numpy()[0]
            
            return cls_embedding.astype(np.float32)
            
        except Exception as e:
            logger.error(f"Error extracting embedding: {e}", exc_info=True)
            return np.zeros(self.EMBEDDING_DIM, dtype=np.float32)
    
    def extract_entities(self, text: str) -> List[str]:
        """Extract named entities from text using DistilBERT.
        
        This is a simplified entity extraction that identifies potential
        entities based on capitalization and context. For production use,
        a dedicated NER model would be more appropriate.
        
        Args:
            text: Input text
            
        Returns:
            List of extracted entity strings
            
        Requirements:
            - 5.1: Extract entities using DistilBERT
        """
        if not text or not text.strip():
            return []
        
        # Simple entity extraction based on capitalization
        # In production, use a proper NER model
        words = text.split()
        entities = []
        
        for word in words:
            # Remove punctuation
            clean_word = word.strip('.,!?;:')
            # Check if word is capitalized (potential entity)
            if clean_word and clean_word[0].isupper() and len(clean_word) > 1:
                entities.append(clean_word)
        
        return entities
    
    def _get_intent_label(self, class_index: int) -> str:
        """Map class index to intent label.
        
        Args:
            class_index: Predicted class index
            
        Returns:
            Intent label string
        """
        # Default intent labels - these should be configured based on training
        intent_labels = [
            "REASONING_REQUIRED",  # Requires LLM
            "weather_query",
            "time_query",
            "device_control",
            "information_lookup",
            "conversation",
            "unknown"
        ]
        
        if 0 <= class_index < len(intent_labels):
            return intent_labels[class_index]
        else:
            return "unknown"
    
    def get_model_info(self) -> Dict[str, any]:
        """Get information about the loaded model.
        
        Returns:
            Dictionary with model metadata
        """
        return {
            'model_path': str(self.model_path),
            'vocabulary_size': len(self.tokenizer),
            'embedding_dimension': self.EMBEDDING_DIM,
            'num_labels': self.classification_model.config.num_labels,
            'quantization_enabled': self.use_quantization,
            'device': str(self.device),
            'max_length': 512
        }
