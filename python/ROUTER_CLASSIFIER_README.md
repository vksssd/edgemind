# DistilBERT Router Classifier

## Overview

The DistilBERT router classifier implements the second stage of the EdgeMind three-stage intelligence pipeline (Reflex → Router → LLM). It provides semantic intent classification with <200ms latency and produces 768-dimensional embeddings for Graph-RAG context retrieval.

## Features

- **Semantic Intent Classification**: Uses DistilBERT (6 layers, 768-dim) for context-aware classification
- **8-bit Quantization**: Reduces model size to ~250MB while maintaining accuracy
- **Fast Inference**: Target latency <200ms (p50), <250ms (p99) on Cortex-A72
- **768-dim Embeddings**: Produces embeddings for Graph-RAG semantic similarity
- **Entity Extraction**: Identifies named entities for knowledge graph operations
- **Context Integration**: Combines query embeddings with context from Graph-RAG

## Architecture

```
Input Text
    ↓
Tokenization (DistilBERT tokenizer)
    ↓
DistilBERT Forward Pass (6 layers, 768-dim)
    ↓
[CLS] Token Embedding (768-dim)
    ↓
    ├─→ Classification Head → Intent + Confidence
    └─→ Embedding Output → Graph-RAG
```

## Requirements

**Validated Requirements:**
- **1.3**: Router stage classification completes within 200ms
- **1.4**: Determines semantic intent and routes appropriately
- **3.5**: Produces 768-dim embeddings for Graph-RAG semantic relevance
- **5.1**: Extracts entities using DistilBERT

## Usage

### Basic Classification

```python
from edgemind.classifier.router import RouterClassifier

# Initialize classifier
classifier = RouterClassifier(
    model_path='/opt/edgemind/models/distilbert-base',
    use_quantization=True
)

# Classify text
result = classifier.classify("What's the weather like today?")

print(f"Intent: {result.intent}")
print(f"Confidence: {result.confidence:.3f}")
print(f"Latency: {result.latency_ms:.2f}ms")
print(f"Embedding shape: {result.embedding.shape}")
```

### Classification with Context

```python
import numpy as np

# Get context embedding from Graph-RAG
context_embedding = np.random.randn(768).astype(np.float32)

# Classify with context
result = classifier.classify(
    "What's the weather?",
    context_embedding=context_embedding
)
```

### Embedding Extraction

```python
# Extract 768-dim embedding for semantic similarity
embedding = classifier.get_embedding("What's the weather?")

# Compute cosine similarity
from numpy.linalg import norm
similarity = np.dot(emb1, emb2) / (norm(emb1) * norm(emb2))
```

### Entity Extraction

```python
# Extract named entities
entities = classifier.extract_entities(
    "John went to Paris and met Mary"
)
# Returns: ['John', 'Paris', 'Mary']
```

## gRPC Service Integration

The router classifier is integrated into the classification gRPC service:

```python
# Server automatically loads router classifier from config
servicer = ClassificationInterfaceServicer(config)

# RouterClassify RPC is now available
response = stub.RouterClassify(
    classifier_pb2.TextRequest(text="What's the weather?")
)

print(f"Intent: {response.intent}")
print(f"Confidence: {response.confidence}")
print(f"Embedding: {response.embedding}")  # 768-dim list
```

## Model Setup

### Option 1: Use Pre-trained DistilBERT

```bash
# Download distilbert-base-uncased
python -c "
from transformers import DistilBertTokenizer, DistilBertForSequenceClassification
tokenizer = DistilBertTokenizer.from_pretrained('distilbert-base-uncased')
model = DistilBertForSequenceClassification.from_pretrained('distilbert-base-uncased')
tokenizer.save_pretrained('/opt/edgemind/models/distilbert-base')
model.save_pretrained('/opt/edgemind/models/distilbert-base')
"
```

### Option 2: Fine-tune for Intent Classification

```python
from transformers import DistilBertForSequenceClassification, Trainer, TrainingArguments

# Load base model
model = DistilBertForSequenceClassification.from_pretrained(
    'distilbert-base-uncased',
    num_labels=7  # Number of intent classes
)

# Fine-tune on your intent classification dataset
training_args = TrainingArguments(
    output_dir='./results',
    num_train_epochs=3,
    per_device_train_batch_size=16,
    per_device_eval_batch_size=64,
    warmup_steps=500,
    weight_decay=0.01,
)

trainer = Trainer(
    model=model,
    args=training_args,
    train_dataset=train_dataset,
    eval_dataset=eval_dataset,
)

trainer.train()

# Save fine-tuned model
model.save_pretrained('/opt/edgemind/models/distilbert-base')
tokenizer.save_pretrained('/opt/edgemind/models/distilbert-base')
```

## Configuration

Update `config/default.yaml`:

```yaml
models:
  distilbert:
    path: /opt/edgemind/models/distilbert-base
    quantization: int8  # Enable 8-bit quantization

pipeline:
  router:
    timeout_ms: 200
    embedding_dim: 768
```

## Performance Optimization

### 8-bit Quantization

The classifier uses PyTorch's dynamic quantization to reduce model size and improve inference speed:

```python
model = torch.quantization.quantize_dynamic(
    model,
    {torch.nn.Linear},
    dtype=torch.qint8
)
```

**Benefits:**
- Model size: ~250MB (vs ~500MB full precision)
- Inference speed: 1.5-2x faster
- Accuracy: <1% degradation

### Latency Optimization

To achieve <200ms latency on Raspberry Pi 4:

1. **Use quantization**: Reduces computation and memory bandwidth
2. **CPU affinity**: Bind to isolated core (see Requirements 7.1, 7.2)
3. **Batch size 1**: Single query inference for lowest latency
4. **Max length 512**: Truncate long inputs to reduce computation

### Memory Usage

- Model weights: ~250MB (quantized)
- Activation memory: ~50MB per query
- Total: ~300MB for router stage

## Testing

### Unit Tests

```bash
# Run all router classifier tests
PYTHONPATH=python/src python -m pytest python/tests/test_router_classifier.py -v

# Run specific test
PYTHONPATH=python/src python -m pytest python/tests/test_router_classifier.py::TestRouterClassifier::test_classify_basic -v
```

### Example Script

```bash
# Run example (requires trained model)
python python/examples/test_router_classifier.py
```

## Intent Labels

The classifier supports the following intent labels (configurable):

- `REASONING_REQUIRED`: Complex queries requiring LLM
- `weather_query`: Weather-related queries
- `time_query`: Time-related queries
- `device_control`: IoT device control commands
- `information_lookup`: Factual information queries
- `conversation`: Conversational queries
- `unknown`: Unrecognized intents

## Integration with Pipeline

The router classifier integrates with the three-stage pipeline:

```
User Query
    ↓
Reflex Stage (FastText <10ms)
    ↓ (if confidence < 0.95)
Router Stage (DistilBERT <200ms) ← YOU ARE HERE
    ↓
    ├─→ Intent Handler (direct execution)
    └─→ LLM Stage (if REASONING_REQUIRED)
```

## Error Handling

The classifier handles errors gracefully:

- **Model not found**: Raises `FileNotFoundError`
- **Model loading failure**: Raises `RuntimeError`
- **Classification error**: Returns safe default (intent=None, confidence=0.0, zero embedding)
- **Invalid context embedding**: Logs warning and continues without context

## Monitoring

The classifier logs important metrics:

```python
logger.info(f"Router classification: text='{text[:50]}...', "
           f"intent={intent}, confidence={confidence:.3f}, "
           f"latency={latency_ms:.2f}ms")

# Latency warning if exceeding target
if latency_ms > 200.0:
    logger.warning(f"Router classification exceeded 200ms target: {latency_ms:.2f}ms")
```

## Future Enhancements

1. **Dedicated NER Model**: Replace simple entity extraction with proper NER
2. **Multi-label Classification**: Support multiple intents per query
3. **Confidence Calibration**: Improve confidence score reliability
4. **Model Distillation**: Further reduce model size while maintaining accuracy
5. **Hardware Acceleration**: Use NEON SIMD instructions for matrix operations

## References

- **Design Document**: `.kiro/specs/edgemind-embedded-assistant/design.md`
- **Requirements**: `.kiro/specs/edgemind-embedded-assistant/requirements.md`
- **Task 7.2**: `.kiro/specs/edgemind-embedded-assistant/tasks.md`
- **DistilBERT Paper**: [Sanh et al., 2019](https://arxiv.org/abs/1910.01108)
