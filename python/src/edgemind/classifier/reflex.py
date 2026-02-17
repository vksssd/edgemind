#!/usr/bin/env python3
"""FastText-based reflex classifier for instant command classification.

This module implements the Reflex Stage of the three-stage intelligence pipeline.
It uses FastText for lightweight, fast classification of strict command patterns
with a target latency of <10ms on Cortex-A72.

Requirements: 1.1, 1.2
"""

import logging
import time
from dataclasses import dataclass
from pathlib import Path
from typing import Optional, Tuple

import fasttext
import numpy as np

logger = logging.getLogger(__name__)


@dataclass
class ClassificationResult:
    """Result of reflex classification.
    
    Attributes:
        intent: Classified intent label (e.g., "lights_on", "timer_set")
        confidence: Confidence score between 0.0 and 1.0
        latency_ms: Classification latency in milliseconds
    """
    intent: Optional[str]
    confidence: float
    latency_ms: float


class ReflexClassifier:
    """FastText-based reflex classifier for instant command classification.
    
    This classifier implements the first stage of the intelligence pipeline,
    providing <10ms classification for strict command patterns. If confidence
    exceeds 0.95, the command can be executed directly without invoking
    subsequent stages.
    
    Algorithm:
        1. Tokenize input text
        2. Generate FastText embedding (300-dim vector)
        3. Apply linear classifier to get logits
        4. Compute softmax and extract max confidence
        5. Return intent and confidence
    
    Characteristics:
        - Model size: ~50MB (compressed)
        - Target latency: <10ms on Cortex-A72
        - Use cases: "turn on lights", "set timer", "what time is it"
        - No context awareness - pure pattern matching
    """
    
    # Confidence threshold for direct execution (Requirements 1.2)
    CONFIDENCE_THRESHOLD = 0.95
    
    def __init__(self, model_path: str):
        """Initialize the reflex classifier.
        
        Args:
            model_path: Path to the FastText model file (.bin format)
            
        Raises:
            FileNotFoundError: If model file doesn't exist
            RuntimeError: If model loading fails
        """
        self.model_path = Path(model_path)
        if not self.model_path.exists():
            raise FileNotFoundError(f"FastText model not found: {model_path}")
        
        logger.info(f"Loading FastText model from {model_path}")
        start_time = time.perf_counter()
        
        try:
            # Suppress FastText warnings
            fasttext.FastText.eprint = lambda x: None
            self.model = fasttext.load_model(str(self.model_path))
            
            load_time = (time.perf_counter() - start_time) * 1000
            logger.info(f"FastText model loaded in {load_time:.2f}ms")
            logger.info(f"Model vocabulary size: {len(self.model.words)}")
            
        except Exception as e:
            logger.error(f"Failed to load FastText model: {e}")
            raise RuntimeError(f"FastText model loading failed: {e}") from e
    
    def classify(self, text: str, k: int = 1) -> ClassificationResult:
        """Classify text using FastText model.
        
        Performs fast intent classification with confidence scoring. Target
        latency is <10ms for p50 and <15ms for p99.
        
        Args:
            text: Input text to classify
            k: Number of top predictions to consider (default: 1)
            
        Returns:
            ClassificationResult with intent, confidence, and latency
            
        Requirements:
            - 1.1: Classification completes within 10ms
            - 1.2: High confidence (>0.95) enables direct execution
        """
        if not text or not text.strip():
            return ClassificationResult(
                intent=None,
                confidence=0.0,
                latency_ms=0.0
            )
        
        # Measure classification latency
        start_time = time.perf_counter()
        
        # Preprocess: lowercase and strip for consistency
        text = text.strip().lower()
        
        # FastText prediction returns (labels, probabilities)
        labels, probabilities = self.model.predict(text, k=k)
        
        # Extract top prediction
        if len(labels) > 0 and len(probabilities) > 0:
            # FastText returns labels with __label__ prefix
            intent = labels[0].replace('__label__', '')
            confidence = float(probabilities[0])
        else:
            intent = None
            confidence = 0.0
        
        # Calculate latency
        latency_ms = (time.perf_counter() - start_time) * 1000
        
        result = ClassificationResult(
            intent=intent,
            confidence=confidence,
            latency_ms=latency_ms
        )
        
        logger.debug(
            f"Reflex classification: text='{text[:50]}...', "
            f"intent={intent}, confidence={confidence:.3f}, "
            f"latency={latency_ms:.2f}ms"
        )
        
        return result
    
    def should_execute_directly(self, result: ClassificationResult) -> bool:
        """Check if classification confidence is high enough for direct execution.
        
        Args:
            result: Classification result to evaluate
            
        Returns:
            True if confidence exceeds threshold (0.95), False otherwise
            
        Requirements:
            - 1.2: High confidence results bypass Router and LLM stages
        """
        return (
            result.intent is not None and 
            result.confidence > self.CONFIDENCE_THRESHOLD
        )
    
    def get_embedding(self, text: str) -> np.ndarray:
        """Get FastText sentence embedding for text.
        
        This method is useful for semantic similarity comparisons or
        debugging purposes.
        
        Args:
            text: Input text
            
        Returns:
            300-dimensional embedding vector as numpy array
        """
        if not text or not text.strip():
            return np.zeros(self.model.get_dimension())
        
        text = text.strip().lower()
        return self.model.get_sentence_vector(text)
    
    def get_model_info(self) -> dict:
        """Get information about the loaded model.
        
        Returns:
            Dictionary with model metadata
        """
        return {
            'model_path': str(self.model_path),
            'vocabulary_size': len(self.model.words),
            'embedding_dimension': self.model.get_dimension(),
            'labels': [label.replace('__label__', '') 
                      for label in self.model.labels],
            'num_labels': len(self.model.labels)
        }
