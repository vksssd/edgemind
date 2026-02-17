# EdgeMind Embedded AI Assistant

EdgeMind is an embedded AI assistant designed to run entirely on a Raspberry Pi 4 Model B (8GB RAM) without internet dependency. The system implements a three-stage hybrid intelligence pipeline: Reflex (FastText <10ms), Router (DistilBERT <200ms), and Reasoning (Llama-3-8B LLM) with speculative decoding acceleration.

## Architecture

The system follows a hybrid micro-kernel design with three layers:

- **C++ Engine**: Performance-critical LLM inference with paged attention, speculative decoding, and continuous batching
- **Go Orchestrator**: Service coordination, state management, knowledge graph, and MQTT broker for IoT control
- **Python Interface**: Full-duplex audio processing with acoustic echo cancellation, speech recognition (Whisper), TTS (Piper), and early classification (FastText/DistilBERT)

## Project Structure

```
edgemind-embedded-assistant/
├── cpp/                    # C++ LLM Engine
│   ├── CMakeLists.txt
│   ├── include/
│   ├── src/
│   └── third_party/
├── go/                     # Go Orchestrator
│   ├── cmd/
│   ├── pkg/
│   └── internal/
├── python/                 # Python Interface
│   ├── src/edgemind/
│   ├── tests/
│   ├── requirements.txt
│   └── setup.py
├── proto/                  # Protocol Buffer definitions
│   ├── llm_engine.proto
│   ├── orchestrator.proto
│   ├── audio.proto
│   └── classifier.proto
├── config/                 # Configuration files
├── scripts/                # Deployment and setup scripts
├── go.mod
├── Makefile
└── README.md
```

## Prerequisites

### Hardware
- Raspberry Pi 4 Model B (8GB RAM)
- MicroSD card (64GB+ recommended)
- USB microphone and speaker (or USB audio interface)

### Software
- Raspberry Pi OS Lite (64-bit) or Alpine Linux with Preempt-RT
- Go 1.21+
- Python 3.9+
- CMake 3.20+
- Protocol Buffers compiler
- gRPC libraries

## Quick Start

### 1. Install System Dependencies

```bash
make install-deps
```

### 2. Generate Protocol Buffers and gRPC Stubs

```bash
make proto
```

This generates:
- Go stubs in `go/pkg/`
- Python stubs in `python/src/edgemind/proto/`
- C++ stubs are generated during CMake build

### 3. Build All Components

```bash
make all
```

This builds:
- C++ LLM engine → `build/edgemind_llm_engine`
- Go orchestrator → `build/edgemind-orchestrator`
- Python virtual environment with all dependencies

### 4. Download Models

```bash
# Create models directory
mkdir -p /opt/edgemind/models

# Download quantized models (instructions TBD)
# - Llama-3-8B (4-bit GPTQ)
# - Llama-160M (8-bit)
# - DistilBERT (8-bit)
# - FastText
# - Whisper Small
# - Piper en-us
```

### 5. Configure System

```bash
cp config/default.yaml config/edgemind.yaml
# Edit config/edgemind.yaml with your settings
```

### 6. Run Services

```bash
# Start LLM engine
./build/edgemind_llm_engine --config config/edgemind.yaml

# Start orchestrator
./build/edgemind-orchestrator --config config/edgemind.yaml

# Start Python services
source python/venv/bin/activate
edgemind-audio --config config/edgemind.yaml
edgemind-classifier --config config/edgemind.yaml
```

## Development

### Building Individual Components

```bash
# Build only Go orchestrator
make go

# Build only C++ engine
make cpp

# Set up only Python environment
make python
```

### Running Tests

```bash
make test
```

### Cleaning Build Artifacts

```bash
make clean
```

## Configuration

Configuration is managed via YAML file. See `config/default.yaml` for all available options:

- Model paths and quantization settings
- Memory limits and CPU affinity
- Pipeline stage timeouts and thresholds
- Graph-RAG parameters
- MQTT broker settings
- Telemetry configuration

## Performance Targets

- **Reflex Stage**: <10ms (p50), <15ms (p99)
- **Router Stage**: <200ms (p50), <250ms (p99)
- **LLM TTFT**: <1.2s
- **LLM Throughput**: >5 tokens/sec (single), >4 tokens/sec (batched)
- **Memory Cap**: 6GB hard limit

## Inter-Process Communication

All components communicate via gRPC over Unix domain sockets for low latency:

- **LLM Engine**: `/tmp/edgemind-llm.sock`
- **Orchestrator**: `/tmp/edgemind-orchestrator.sock`
- **Audio Interface**: `/tmp/edgemind-audio.sock`
- **Classifier**: `/tmp/edgemind-classifier.sock`

## License

[License TBD]

## Contributing

[Contributing guidelines TBD]
