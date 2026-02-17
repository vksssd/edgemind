# EdgeMind Architecture Overview

## System Design

EdgeMind follows a hybrid micro-kernel architecture with three distinct layers:

### 1. C++ Engine Layer (Performance-Critical)
**Location**: `cpp/`

**Responsibilities**:
- LLM inference with Llama-3-8B (4-bit GPTQ quantization)
- Speculative decoding with Llama-160M draft model
- Paged attention for memory-efficient KV cache (256KB blocks)
- Continuous batching with slot-based scheduling (4 concurrent slots)

**Key Components**:
- `PagedAttentionManager`: Manages 256KB page blocks for KV cache
- `BatchScheduler`: Slot-based scheduler for concurrent queries
- `SpeculativeDecoder`: Draft model prediction and verification
- `LLMServiceImpl`: gRPC service implementation

**Dependencies**:
- llama.cpp for LLM inference
- gRPC for inter-process communication
- Protocol Buffers for message serialization

### 2. Go Orchestrator Layer (Coordination)
**Location**: `go/`

**Responsibilities**:
- Three-stage pipeline routing (Reflex → Router → LLM)
- Knowledge graph management (SQLite)
- Predictive pre-computation engine
- MQTT broker for IoT device control
- Telemetry collection and aggregation
- Memory management coordination

**Key Components** (to be implemented):
- `PipelineRouter`: Routes queries through stages
- `KnowledgeGraphManager`: SQLite operations with Graph-RAG
- `PreComputationScheduler`: Pattern analysis and caching
- `MQTTBroker`: Embedded Mosquitto broker
- `TelemetryCollector`: Metrics aggregation

**Dependencies**:
- gRPC for service coordination
- SQLite for knowledge graph storage
- Paho MQTT for IoT communication
- YAML for configuration

### 3. Python Interface Layer (Audio & Classification)
**Location**: `python/`

**Responsibilities**:
- Full-duplex audio processing with acoustic echo cancellation
- Speech-to-text (Whisper)
- Text-to-speech (Piper)
- Reflex classification (FastText <10ms)
- Router classification (DistilBERT <200ms)

**Key Components** (to be implemented):
- `AudioPipeline`: PyAudio + speexdsp for echo cancellation
- `WhisperTranscriber`: Streaming transcription
- `PiperSynthesizer`: Low-latency TTS
- `ReflexClassifier`: FastText wrapper
- `RouterClassifier`: DistilBERT with embedding extraction

**Dependencies**:
- transformers for DistilBERT
- openai-whisper for speech recognition
- piper-tts for speech synthesis
- fasttext for reflex classification
- PyAudio for audio I/O

## Inter-Process Communication

All components communicate via gRPC over Unix domain sockets:

```
┌─────────────────┐
│  Python Layer   │
│  Audio + Class  │
└────────┬────────┘
         │ gRPC
┌────────▼────────┐
│   Go Layer      │
│  Orchestrator   │
└────────┬────────┘
         │ gRPC
┌────────▼────────┐
│   C++ Layer     │
│   LLM Engine    │
└─────────────────┘
```

## Data Flow

### Query Processing Pipeline

1. **Audio Input** → Python Audio Pipeline
   - Voice Activity Detection
   - Whisper transcription
   - Pass text to Reflex stage

2. **Reflex Stage** → Python FastText
   - <10ms classification
   - If confidence >0.95: Execute directly
   - Else: Pass to Router stage

3. **Router Stage** → Python DistilBERT
   - <200ms semantic classification
   - Extract 768-dim embedding
   - Determine intent or invoke LLM

4. **Reasoning Stage** → C++ LLM Engine
   - Retrieve context from Graph-RAG
   - Generate response with speculative decoding
   - Stream tokens back

5. **Audio Output** → Python Piper TTS
   - Synthesize speech
   - Play through speakers

### Knowledge Graph Updates

1. Extract entities from query (DistilBERT)
2. Resolve entities in graph (fuzzy matching)
3. Update edge weights (recency, frequency, relevance)
4. Persist to SQLite (<100ms)

### IoT Device Control

1. Classify intent as device command
2. Publish MQTT message (QoS 1)
3. Subscribe to device status updates
4. Update knowledge graph with device state

## Memory Management

### Budget Allocation (6GB total)
- LLM model weights: ~4.5GB (4-bit GPTQ)
- KV cache pages: ~1GB (256KB × ~4000 pages)
- DistilBERT: ~250MB (8-bit)
- FastText: ~50MB
- Whisper: ~150MB
- System overhead: ~50MB

### Thresholds
- **5.5GB**: Trigger GC and cache eviction
- **5.8GB**: Disable speculative decoding and pre-computation
- **6.0GB**: Reject new queries

### ZRAM (Optional)
- 2GB compressed swap with LZ4
- Target compression ratio: >2:1
- Reduces memory pressure for inactive pages

## Performance Targets

| Stage | Latency (p50) | Latency (p99) |
|-------|---------------|---------------|
| Reflex | <10ms | <15ms |
| Router | <200ms | <250ms |
| LLM TTFT | <1.2s | - |

| Metric | Target |
|--------|--------|
| LLM Throughput (single) | >5 tokens/sec |
| LLM Throughput (batched) | >4 tokens/sec |
| Speculative Speedup | 1.5-2.0x |
| Memory Cap | 6GB hard limit |

## Configuration

All system parameters are configurable via YAML:
- Model paths and quantization settings
- Memory limits and CPU affinity
- Pipeline timeouts and thresholds
- Graph-RAG parameters
- MQTT broker settings
- Telemetry configuration

See `config/default.yaml` for complete reference.

## Build System

### Makefile Targets
- `make proto`: Generate Protocol Buffer stubs
- `make go`: Build Go orchestrator
- `make cpp`: Build C++ LLM engine
- `make python`: Set up Python environment
- `make all`: Build all components
- `make clean`: Remove build artifacts
- `make test`: Run all tests

### Dependencies
- Protocol Buffers compiler
- gRPC libraries (C++, Go, Python)
- CMake 3.20+
- Go 1.21+
- Python 3.9+
- llama.cpp (cloned into `cpp/third_party/`)

## Deployment

### Raspberry Pi Setup
1. Install dependencies: `./scripts/install-deps.sh`
2. Run setup: `./scripts/setup.sh`
3. Download models to `/opt/edgemind/models/`
4. Configure: `cp config/default.yaml config/edgemind.yaml`
5. Start services (systemd or manual)

### CPU Isolation (Optional)
For real-time performance on Raspberry Pi:
- Isolate cores 2-3 for LLM and audio
- Configure kernel boot parameters
- Set real-time priorities (LLM: 60, Audio: 80)

See design document for detailed CPU isolation setup.
