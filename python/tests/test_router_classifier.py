#!/usr/bin/env python3
"""Unit tests for DistilBERT router classifier.

Tests the router classifier implementation including:
- Semantic intent classification
- 768-dim embedding extraction
- Latency optimization (<200ms)
- Entity extraction
- Context integration

Requirements: 1.3, 1.4, 3.5, 5.1
"""

import unittest
from unittest.mock import Mock, patch, MagicMock
import numpy as np
import torch

from edgemind.classifier.router import RouterClassifier, RouterResult


class TestRouterClassifier(unittest.TestCase):
    """Test cases for RouterClassifier."""
    
    @patch('edgemind.classifier.router.DistilBertTokenizer')
    @patch('edgemind.classifier.router.DistilBertModel')
    @patch('edgemind.classifier.router.DistilBertForSequenceClassification')
    def setUp(self, mock_classification_model, mock_embedding_model, mock_tokenizer):
        """Set up test fixtures with mocked models."""
        # Mock tokenizer
        self.mock_tokenizer = Mock()
        self.mock_tokenizer.__len__ = Mock(return_value=30522)
        mock_tokenizer.from_pretrained.return_value = self.mock_tokenizer
        
        # Mock embedding model
        self.mock_embedding_model = Mock()
        mock_embedding_outputs = Mock()
        mock_embedding_outputs.last_hidden_state = torch.randn(1, 10, 768)
        self.mock_embedding_model.return_value = mock_embedding_outputs
        mock_embedding_model.from_pretrained.return_value = self.mock_embedding_model
        
        # Mock classification model
        self.mock_classification_model = Mock()
        self.mock_classification_model.config.num_labels = 7
        mock_classification_outputs = Mock()
        mock_classification_outputs.logits = torch.randn(1, 7)
        self.mock_classification_model.return_value = mock_classification_outputs
        mock_classification_model.from_pretrained.return_value = self.mock_classification_model
        
        # Mock quantization
        with patch('torch.quantization.quantize_dynamic', side_effect=lambda m, *args, **kwargs: m):
            # Create classifier with mocked models
            with patch('pathlib.Path.exists', return_value=True):
                self.classifier = RouterClassifier(
                    model_path='/fake/path/to/distilbert',
                    use_quantization=True
                )
    
    def test_initialization(self):
        """Test classifier initialization."""
        self.assertIsNotNone(self.classifier)
        self.assertEqual(self.classifier.EMBEDDING_DIM, 768)
        self.assertEqual(self.classifier.LATENCY_TARGET_MS, 200.0)
        self.assertTrue(self.classifier.use_quantization)
    
    def test_classify_basic(self):
        """Test basic classification functionality."""
        # Mock tokenizer output
        self.mock_tokenizer.return_value = {
            'input_ids': torch.tensor([[101, 2054, 2003, 1996, 4633, 102]]),
            'attention_mask': torch.tensor([[1, 1, 1, 1, 1, 1]])
        }
        
        # Perform classification
        result = self.classifier.classify("What is the weather?")
        
        # Verify result structure
        self.assertIsInstance(result, RouterResult)
        self.assertIsNotNone(result.intent)
        self.assertGreaterEqual(result.confidence, 0.0)
        self.assertLessEqual(result.confidence, 1.0)
        self.assertEqual(result.embedding.shape, (768,))
        self.assertGreater(result.latency_ms, 0.0)
    
    def test_classify_empty_text(self):
        """Test classification with empty text."""
        result = self.classifier.classify("")
        
        self.assertIsNone(result.intent)
        self.assertEqual(result.confidence, 0.0)
        self.assertEqual(result.embedding.shape, (768,))
        self.assertTrue(np.all(result.embedding == 0.0))
        self.assertEqual(result.latency_ms, 0.0)
    
    def test_classify_with_context_embedding(self):
        """Test classification with context embedding."""
        # Mock tokenizer output
        self.mock_tokenizer.return_value = {
            'input_ids': torch.tensor([[101, 2054, 2003, 1996, 4633, 102]]),
            'attention_mask': torch.tensor([[1, 1, 1, 1, 1, 1]])
        }
        
        # Create context embedding
        context_embedding = np.random.randn(768).astype(np.float32)
        
        # Perform classification with context
        result = self.classifier.classify("What is the weather?", context_embedding)
        
        # Verify result
        self.assertIsInstance(result, RouterResult)
        self.assertEqual(result.embedding.shape, (768,))
        # Embedding should be different from pure classification due to context
        self.assertIsNotNone(result.intent)
    
    def test_classify_with_invalid_context_embedding(self):
        """Test classification with invalid context embedding dimension."""
        # Mock tokenizer output
        self.mock_tokenizer.return_value = {
            'input_ids': torch.tensor([[101, 2054, 2003, 1996, 4633, 102]]),
            'attention_mask': torch.tensor([[1, 1, 1, 1, 1, 1]])
        }
        
        # Create invalid context embedding (wrong dimension)
        context_embedding = np.random.randn(512).astype(np.float32)
        
        # Should handle gracefully
        result = self.classifier.classify("What is the weather?", context_embedding)
        
        self.assertIsInstance(result, RouterResult)
        self.assertEqual(result.embedding.shape, (768,))
    
    def test_get_embedding(self):
        """Test embedding extraction."""
        # Mock tokenizer output
        self.mock_tokenizer.return_value = {
            'input_ids': torch.tensor([[101, 2054, 2003, 1996, 4633, 102]]),
            'attention_mask': torch.tensor([[1, 1, 1, 1, 1, 1]])
        }
        
        # Get embedding
        embedding = self.classifier.get_embedding("What is the weather?")
        
        # Verify embedding
        self.assertEqual(embedding.shape, (768,))
        self.assertEqual(embedding.dtype, np.float32)
    
    def test_get_embedding_empty_text(self):
        """Test embedding extraction with empty text."""
        embedding = self.classifier.get_embedding("")
        
        self.assertEqual(embedding.shape, (768,))
        self.assertTrue(np.all(embedding == 0.0))
    
    def test_extract_entities(self):
        """Test entity extraction from text."""
        # Test with capitalized entities
        entities = self.classifier.extract_entities("What is the weather in Paris today?")
        
        # Should extract "Paris" as an entity
        self.assertIn("Paris", entities)
        self.assertIsInstance(entities, list)
    
    def test_extract_entities_multiple(self):
        """Test entity extraction with multiple entities."""
        entities = self.classifier.extract_entities("John went to New York and met Mary.")
        
        # Should extract multiple entities
        self.assertIn("John", entities)
        self.assertIn("New", entities)
        self.assertIn("York", entities)
        self.assertIn("Mary", entities)
    
    def test_extract_entities_empty_text(self):
        """Test entity extraction with empty text."""
        entities = self.classifier.extract_entities("")
        
        self.assertEqual(entities, [])
    
    def test_get_model_info(self):
        """Test model information retrieval."""
        info = self.classifier.get_model_info()
        
        self.assertIsInstance(info, dict)
        self.assertIn('model_path', info)
        self.assertIn('vocabulary_size', info)
        self.assertIn('embedding_dimension', info)
        self.assertIn('num_labels', info)
        self.assertIn('quantization_enabled', info)
        self.assertEqual(info['embedding_dimension'], 768)
        self.assertTrue(info['quantization_enabled'])
    
    def test_intent_label_mapping(self):
        """Test intent label mapping from class indices."""
        # Test valid indices
        self.assertEqual(self.classifier._get_intent_label(0), "REASONING_REQUIRED")
        self.assertEqual(self.classifier._get_intent_label(1), "weather_query")
        self.assertEqual(self.classifier._get_intent_label(2), "time_query")
        
        # Test invalid index
        self.assertEqual(self.classifier._get_intent_label(999), "unknown")
    
    def test_latency_warning(self):
        """Test that latency warnings are logged when exceeding target."""
        # Mock tokenizer output
        self.mock_tokenizer.return_value = {
            'input_ids': torch.tensor([[101, 2054, 2003, 1996, 4633, 102]]),
            'attention_mask': torch.tensor([[1, 1, 1, 1, 1, 1]])
        }
        
        # Add delay to simulate slow classification
        def slow_forward(*args, **kwargs):
            import time
            time.sleep(0.25)  # 250ms delay
            mock_outputs = Mock()
            mock_outputs.last_hidden_state = torch.randn(1, 10, 768)
            return mock_outputs
        
        self.mock_embedding_model.side_effect = slow_forward
        
        with self.assertLogs('edgemind.classifier.router', level='WARNING') as cm:
            result = self.classifier.classify("What is the weather?")
            
            # Should log warning about exceeding latency target
            self.assertTrue(any('exceeded' in msg for msg in cm.output))
            self.assertGreater(result.latency_ms, 200.0)


class TestRouterClassifierIntegration(unittest.TestCase):
    """Integration tests for RouterClassifier (requires actual model)."""
    
    def test_model_not_found(self):
        """Test error handling when model path doesn't exist."""
        with self.assertRaises(FileNotFoundError):
            RouterClassifier(model_path='/nonexistent/path')
    
    @patch('edgemind.classifier.router.DistilBertTokenizer')
    @patch('edgemind.classifier.router.DistilBertModel')
    @patch('edgemind.classifier.router.DistilBertForSequenceClassification')
    def test_model_loading_error(self, mock_classification_model, mock_embedding_model, mock_tokenizer):
        """Test error handling when model loading fails."""
        # Mock model loading to raise exception
        mock_tokenizer.from_pretrained.side_effect = Exception("Model loading failed")
        
        with patch('pathlib.Path.exists', return_value=True):
            with self.assertRaises(RuntimeError):
                RouterClassifier(model_path='/fake/path')
    
    @patch('edgemind.classifier.router.DistilBertTokenizer')
    @patch('edgemind.classifier.router.DistilBertModel')
    @patch('edgemind.classifier.router.DistilBertForSequenceClassification')
    def test_classification_error_handling(self, mock_classification_model, mock_embedding_model, mock_tokenizer):
        """Test error handling during classification."""
        # Set up mocks with proper __len__ support
        mock_tok = Mock()
        mock_tok.__len__ = Mock(return_value=30522)
        mock_tokenizer.from_pretrained.return_value = mock_tok
        
        mock_emb = Mock()
        mock_emb.to = Mock(return_value=mock_emb)
        mock_emb.eval = Mock(return_value=mock_emb)
        mock_embedding_model.from_pretrained.return_value = mock_emb
        
        mock_cls = Mock()
        mock_cls.config.num_labels = 7
        mock_cls.to = Mock(return_value=mock_cls)
        mock_cls.eval = Mock(return_value=mock_cls)
        mock_classification_model.from_pretrained.return_value = mock_cls
        
        with patch('torch.quantization.quantize_dynamic', side_effect=lambda m, *args, **kwargs: m):
            with patch('pathlib.Path.exists', return_value=True):
                classifier = RouterClassifier(model_path='/fake/path')
                
                # Mock tokenizer to raise exception
                classifier.tokenizer.side_effect = Exception("Tokenization failed")
                
                # Should handle error gracefully
                result = classifier.classify("test text")
                
                self.assertIsNone(result.intent)
                self.assertEqual(result.confidence, 0.0)
                self.assertEqual(result.embedding.shape, (768,))


if __name__ == '__main__':
    unittest.main()
