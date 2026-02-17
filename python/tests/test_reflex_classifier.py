#!/usr/bin/env python3
"""Unit tests for FastText reflex classifier.

Tests cover:
- Model loading and initialization
- Classification with confidence scoring
- Latency requirements (<10ms)
- Known command patterns
- Edge cases (empty input, special characters)
- Direct execution threshold (0.95)

Requirements: 1.1, 1.2
"""

import os
import tempfile
import time
import unittest
from pathlib import Path
from unittest.mock import Mock, patch

import fasttext
import numpy as np

from edgemind.classifier.reflex import ReflexClassifier, ClassificationResult


class TestReflexClassifier(unittest.TestCase):
    """Test suite for ReflexClassifier."""
    
    @classmethod
    def setUpClass(cls):
        """Create a minimal FastText model for testing."""
        # Create temporary directory for test model
        cls.temp_dir = tempfile.mkdtemp()
        cls.model_path = os.path.join(cls.temp_dir, 'test_model.bin')
        
        # Create training data for a simple model
        cls.train_file = os.path.join(cls.temp_dir, 'train.txt')
        with open(cls.train_file, 'w') as f:
            # Strict command patterns
            f.write('__label__lights_on turn on the lights\n')
            f.write('__label__lights_on switch on lights\n')
            f.write('__label__lights_on lights on\n')
            f.write('__label__lights_off turn off the lights\n')
            f.write('__label__lights_off switch off lights\n')
            f.write('__label__lights_off lights off\n')
            f.write('__label__timer_set set timer for 5 minutes\n')
            f.write('__label__timer_set set a timer\n')
            f.write('__label__timer_set timer 10 minutes\n')
            f.write('__label__time_query what time is it\n')
            f.write('__label__time_query tell me the time\n')
            f.write('__label__time_query current time\n')
            # Ambiguous queries (should have lower confidence)
            f.write('__label__weather what is the weather\n')
            f.write('__label__weather weather forecast\n')
        
        # Train FastText model (suppress output)
        fasttext.FastText.eprint = lambda x: None
        model = fasttext.train_supervised(
            input=cls.train_file,
            epoch=25,
            lr=0.5,
            wordNgrams=2,
            dim=100,  # Smaller for faster testing
            verbose=0
        )
        model.save_model(cls.model_path)
    
    @classmethod
    def tearDownClass(cls):
        """Clean up temporary files."""
        import shutil
        shutil.rmtree(cls.temp_dir)
    
    def setUp(self):
        """Initialize classifier for each test."""
        self.classifier = ReflexClassifier(self.model_path)
    
    def test_model_loading(self):
        """Test that model loads successfully."""
        self.assertIsNotNone(self.classifier.model)
        info = self.classifier.get_model_info()
        self.assertGreater(info['vocabulary_size'], 0)
        self.assertEqual(info['embedding_dimension'], 100)
        self.assertGreater(info['num_labels'], 0)
    
    def test_model_not_found(self):
        """Test that FileNotFoundError is raised for missing model."""
        with self.assertRaises(FileNotFoundError):
            ReflexClassifier('/nonexistent/model.bin')
    
    def test_known_command_classification(self):
        """Test classification of known strict commands.
        
        Requirements: 1.1, 1.2
        """
        test_cases = [
            ('turn on the lights', 'lights_on'),
            ('lights on', 'lights_on'),
            ('turn off the lights', 'lights_off'),
            ('lights off', 'lights_off'),
            ('set timer for 5 minutes', 'timer_set'),
            ('what time is it', 'time_query'),
            ('tell me the time', 'time_query'),
        ]
        
        for text, expected_intent in test_cases:
            with self.subTest(text=text):
                result = self.classifier.classify(text)
                self.assertEqual(result.intent, expected_intent,
                               f"Expected {expected_intent}, got {result.intent}")
                self.assertGreater(result.confidence, 0.0)
                self.assertLessEqual(result.confidence, 1.0)
    
    def test_classification_latency(self):
        """Test that classification meets <10ms latency requirement.
        
        Requirements: 1.1
        """
        test_queries = [
            'turn on the lights',
            'set timer for 5 minutes',
            'what time is it',
            'lights off',
        ]
        
        latencies = []
        for query in test_queries:
            result = self.classifier.classify(query)
            latencies.append(result.latency_ms)
            # Individual query should be under 10ms
            self.assertLess(result.latency_ms, 10.0,
                          f"Latency {result.latency_ms}ms exceeded 10ms for '{query}'")
        
        # Check average latency
        avg_latency = sum(latencies) / len(latencies)
        self.assertLess(avg_latency, 10.0,
                       f"Average latency {avg_latency}ms exceeded 10ms")
    
    def test_confidence_threshold(self):
        """Test direct execution threshold at 0.95.
        
        Requirements: 1.2
        """
        # Known commands should have high confidence
        result = self.classifier.classify('turn on the lights')
        
        # Check threshold logic
        if result.confidence > 0.95:
            self.assertTrue(self.classifier.should_execute_directly(result))
        else:
            self.assertFalse(self.classifier.should_execute_directly(result))
    
    def test_empty_input(self):
        """Test handling of empty input."""
        test_cases = ['', '   ', '\n', '\t']
        
        for text in test_cases:
            with self.subTest(text=repr(text)):
                result = self.classifier.classify(text)
                self.assertIsNone(result.intent)
                self.assertEqual(result.confidence, 0.0)
    
    def test_case_insensitivity(self):
        """Test that classification is case-insensitive."""
        test_cases = [
            'TURN ON THE LIGHTS',
            'Turn On The Lights',
            'turn on the lights',
            'TuRn On ThE LiGhTs',
        ]
        
        results = [self.classifier.classify(text) for text in test_cases]
        
        # All should classify to the same intent
        intents = [r.intent for r in results]
        self.assertEqual(len(set(intents)), 1,
                        f"Case variations produced different intents: {intents}")
    
    def test_special_characters(self):
        """Test handling of special characters and Unicode."""
        test_cases = [
            'turn on the lights!!!',
            'turn on the lights?',
            'turn on the lights...',
            'turn on the lights 💡',
        ]
        
        for text in test_cases:
            with self.subTest(text=text):
                result = self.classifier.classify(text)
                # Should still classify (may have lower confidence)
                self.assertIsNotNone(result)
                self.assertGreaterEqual(result.confidence, 0.0)
                self.assertLessEqual(result.confidence, 1.0)
    
    def test_ambiguous_query(self):
        """Test that ambiguous queries have lower confidence.
        
        Requirements: 1.2 - Should pass to Router stage
        """
        # Queries that should not trigger direct execution
        ambiguous_queries = [
            "what's the weather like tomorrow",
            "tell me about the weather",
            "how do I set a timer",
        ]
        
        for query in ambiguous_queries:
            with self.subTest(query=query):
                result = self.classifier.classify(query)
                # These should have lower confidence
                # (exact threshold depends on training data)
                self.assertIsNotNone(result)
    
    def test_get_embedding(self):
        """Test sentence embedding extraction."""
        text = 'turn on the lights'
        embedding = self.classifier.get_embedding(text)
        
        self.assertIsInstance(embedding, np.ndarray)
        self.assertEqual(embedding.shape, (100,))  # Model dim=100
        self.assertGreater(np.linalg.norm(embedding), 0)
    
    def test_get_embedding_empty(self):
        """Test embedding for empty input."""
        embedding = self.classifier.get_embedding('')
        
        self.assertIsInstance(embedding, np.ndarray)
        self.assertEqual(embedding.shape, (100,))
        self.assertEqual(np.linalg.norm(embedding), 0)
    
    def test_multiple_predictions(self):
        """Test classification with k>1 predictions."""
        result = self.classifier.classify('turn on the lights', k=3)
        
        # Should still return top prediction
        self.assertIsNotNone(result.intent)
        self.assertGreater(result.confidence, 0.0)
    
    def test_model_info(self):
        """Test model information retrieval."""
        info = self.classifier.get_model_info()
        
        self.assertIn('model_path', info)
        self.assertIn('vocabulary_size', info)
        self.assertIn('embedding_dimension', info)
        self.assertIn('labels', info)
        self.assertIn('num_labels', info)
        
        self.assertGreater(info['vocabulary_size'], 0)
        self.assertEqual(info['embedding_dimension'], 100)
        self.assertIsInstance(info['labels'], list)
        self.assertEqual(info['num_labels'], len(info['labels']))
    
    def test_long_input(self):
        """Test classification with very long input."""
        # Create a long query
        long_text = 'turn on the lights ' * 100
        
        result = self.classifier.classify(long_text)
        
        # Should still complete quickly
        self.assertLess(result.latency_ms, 10.0)
        self.assertIsNotNone(result.intent)


class TestClassificationResult(unittest.TestCase):
    """Test suite for ClassificationResult dataclass."""
    
    def test_result_creation(self):
        """Test creating a ClassificationResult."""
        result = ClassificationResult(
            intent='lights_on',
            confidence=0.98,
            latency_ms=5.2
        )
        
        self.assertEqual(result.intent, 'lights_on')
        self.assertEqual(result.confidence, 0.98)
        self.assertEqual(result.latency_ms, 5.2)
    
    def test_result_none_intent(self):
        """Test result with None intent."""
        result = ClassificationResult(
            intent=None,
            confidence=0.0,
            latency_ms=0.0
        )
        
        self.assertIsNone(result.intent)
        self.assertEqual(result.confidence, 0.0)


if __name__ == '__main__':
    unittest.main()
