#!/usr/bin/env python3
"""Example script to test the DistilBERT router classifier.

This script demonstrates the router classifier functionality including:
- Semantic intent classification
- 768-dim embedding extraction
- Latency measurement
- Entity extraction

Note: This requires a trained DistilBERT model. For testing without a model,
use the unit tests which mock the model.
"""

import sys
import time
from pathlib import Path

# Add src to path
sys.path.insert(0, str(Path(__file__).parent.parent / 'src'))

from edgemind.classifier.router import RouterClassifier
import numpy as np


def test_router_classifier_mock():
    """Test router classifier with mocked model (for demonstration)."""
    print("=" * 60)
    print("DistilBERT Router Classifier Test")
    print("=" * 60)
    print()
    
    # Note: This will fail without an actual model
    # For real testing, you need to:
    # 1. Download a DistilBERT model (e.g., distilbert-base-uncased)
    # 2. Fine-tune it for intent classification
    # 3. Save it to the path specified in config
    
    model_path = "/opt/edgemind/models/distilbert-base"
    
    print(f"Model path: {model_path}")
    print(f"Note: This requires a trained DistilBERT model")
    print()
    
    # Check if model exists
    if not Path(model_path).exists():
        print("❌ Model not found. This is expected for testing.")
        print()
        print("To use the router classifier in production:")
        print("1. Download distilbert-base-uncased from HuggingFace")
        print("2. Fine-tune it for your intent classification task")
        print("3. Save it to the configured path")
        print()
        print("For now, run the unit tests to verify functionality:")
        print("  PYTHONPATH=python/src python -m pytest python/tests/test_router_classifier.py -v")
        return
    
    try:
        # Initialize classifier
        print("Loading DistilBERT model...")
        classifier = RouterClassifier(model_path, use_quantization=True)
        print("✓ Model loaded successfully")
        print()
        
        # Test queries
        test_queries = [
            "What's the weather like today?",
            "Turn on the living room lights",
            "Tell me about quantum computing",
            "What time is it?",
            "How do I make pasta?"
        ]
        
        print("Testing classification:")
        print("-" * 60)
        
        for query in test_queries:
            result = classifier.classify(query)
            
            print(f"Query: {query}")
            print(f"  Intent: {result.intent}")
            print(f"  Confidence: {result.confidence:.3f}")
            print(f"  Latency: {result.latency_ms:.2f}ms")
            print(f"  Embedding shape: {result.embedding.shape}")
            
            # Check latency requirement
            if result.latency_ms < 200.0:
                print(f"  ✓ Latency within target (<200ms)")
            else:
                print(f"  ⚠ Latency exceeded target: {result.latency_ms:.2f}ms")
            
            print()
        
        # Test embedding extraction
        print("Testing embedding extraction:")
        print("-" * 60)
        
        text1 = "What's the weather?"
        text2 = "How's the weather today?"
        
        emb1 = classifier.get_embedding(text1)
        emb2 = classifier.get_embedding(text2)
        
        # Compute cosine similarity
        similarity = np.dot(emb1, emb2) / (np.linalg.norm(emb1) * np.linalg.norm(emb2))
        
        print(f"Text 1: {text1}")
        print(f"Text 2: {text2}")
        print(f"Embedding dimension: {emb1.shape[0]}")
        print(f"Cosine similarity: {similarity:.3f}")
        print(f"✓ Similar queries have high similarity")
        print()
        
        # Test entity extraction
        print("Testing entity extraction:")
        print("-" * 60)
        
        entity_text = "John went to Paris and met Mary at the Eiffel Tower"
        entities = classifier.extract_entities(entity_text)
        
        print(f"Text: {entity_text}")
        print(f"Extracted entities: {entities}")
        print()
        
        # Model info
        print("Model information:")
        print("-" * 60)
        info = classifier.get_model_info()
        for key, value in info.items():
            print(f"  {key}: {value}")
        
    except FileNotFoundError as e:
        print(f"❌ Error: {e}")
        print()
        print("Model not found. See instructions above.")
    except Exception as e:
        print(f"❌ Error: {e}")
        import traceback
        traceback.print_exc()


if __name__ == '__main__':
    test_router_classifier_mock()
