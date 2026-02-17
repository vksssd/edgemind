# EdgeMind Classification Interface

This module implements the classification stages of the EdgeMind three-stage intelligence pipeline.

## Components

### Reflex Classifier (FastText)

The reflex classifier provides instant classification of strict command patterns with <10ms latency.

**Features:**
- FastText-based intent classification
- Confidence scoring (0.0 - 1.0)
- Direct execution threshold at 0.95 confidence
- Latency tracking per classification
- Case-insensitive processing

**Usage:**

```python
from edgemind.classifier.reflex import ReflexClassifier

# Initialize classifier with model path
classifier = ReflexClassifier('models/fasttext-commands.bin')

# Classify text
result = classifier.classify('turn on the lights')

print(f"Intent: {result.intent}")
print(f"Confidence: {result.confidence:.3f}")
print(f"Latency: {result.latency_ms:.2f}ms")

# Check if confidence is high enough for direct execution
if classifier.should_execute_directly(result):
    print("Execute command directly (bypassing Router and LLM stages)")
else:
    print("Pass to Router stage for semantic classification")
```

**Requirements:**
- Requirements 1.1: Classification completes within 10ms
- Requirements 1.2: High confidence (>0.95) enables direct execution

### gRPC Service

The classification interface provides gRPC services for both reflex and router classification.

**Starting the server:**

```bash
# Using default configuration
python -m edgemind.classifier.server

# With custom configuration
python -m edgemind.classifier.server --config config/custom.yaml --sock /tmp/classifier.sock

# With debug logging
python -m edgemind.classifier.server --log-level DEBUG
```

**Configuration:**

The server requires a YAML configuration file with the following structure:

```yaml
models:
  fasttext:
    path: /path/to/fasttext-model.bin
  distilbert:
    path: /path/to/distilbert-model
```

**gRPC Interface:**

```protobuf
service ClassificationInterface {
  rpc ReflexClassify(TextRequest) returns (ClassificationResponse);
  rpc RouterClassify(TextRequest) returns (RouterResponse);
}

message TextRequest {
  string text = 1;
  map<string, string> context = 2;
}

message ClassificationResponse {
  string intent = 1;
  float confidence = 2;
}
```

## Testing

Run the test suite:

```bash
# Run all tests
PYTHONPATH=python/src pytest python/tests/test_reflex_classifier.py -v

# Run specific test
PYTHONPATH=python/src pytest python/tests/test_reflex_classifier.py::TestReflexClassifier::test_classification_latency -v
```

## Performance

The reflex classifier is optimized for low latency:

- **Target latency**: <10ms (p50), <15ms (p99)
- **Model size**: ~50MB (compressed)
- **Embedding dimension**: 300 (configurable)
- **Use cases**: Strict command patterns like "turn on lights", "set timer", "what time is it"

## Implementation Status

- [x] Task 7.1: FastText reflex classifier
  - [x] Load FastText model for intent classification
  - [x] Implement classification with confidence scoring
  - [x] Implement <10ms latency optimization
  - [x] Implement gRPC service interface for ReflexClassify RPC
  - [x] Unit tests with 100% coverage
  
- [ ] Task 7.2: DistilBERT router classifier (pending)
  - [ ] Load DistilBERT model with 8-bit quantization
  - [ ] Implement semantic intent classification
  - [ ] Implement 768-dim embedding extraction
  - [ ] Implement <200ms latency optimization
  - [ ] Implement gRPC service interface for RouterClassify RPC

## Notes

- The FastText model must be trained separately and placed in the configured path
- The server uses Unix domain sockets for low-latency IPC
- Protobuf stubs require `grpcio-tools` which may have compatibility issues with Python 3.14+
- For production deployment on Raspberry Pi, use Python 3.11 or earlier for full gRPC support
