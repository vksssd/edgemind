# Protocol Buffer Definitions

This directory contains the Protocol Buffer definitions for inter-process communication in EdgeMind.

## Services

### LLM Engine (`llm_engine.proto`)
- **Generate**: Stream tokens for a prompt with speculative decoding
- **GetStats**: Retrieve engine performance metrics
- **EvictCache**: Free memory by evicting cached pages

### Orchestrator (`orchestrator.proto`)
- **ProcessQuery**: Process user queries through the three-stage pipeline
- **UpdateKnowledgeGraph**: Update the knowledge graph with new entities
- **GetTelemetry**: Retrieve system telemetry data
- **ControlDevice**: Control IoT devices via MQTT

### Audio Interface (`audio.proto`)
- **StreamAudio**: Bidirectional streaming for audio transcription
- **Synthesize**: Text-to-speech synthesis

### Classification Interface (`classifier.proto`)
- **ReflexClassify**: Fast classification using FastText (<10ms)
- **RouterClassify**: Semantic classification using DistilBERT (<200ms)

## Generating Stubs

Run `make proto` from the project root to generate stubs for all languages:

```bash
make proto
```

This generates:
- **Go**: `go/pkg/{llm,orchestrator,audio,classifier}/*.pb.go`
- **Python**: `python/src/edgemind/proto/*_pb2.py` and `*_pb2_grpc.py`
- **C++**: Generated during CMake build in `cpp/build/`

## Communication

All services communicate via Unix domain sockets for low latency:

- LLM Engine: `/tmp/edgemind-llm.sock`
- Orchestrator: `/tmp/edgemind-orchestrator.sock`
- Audio Interface: `/tmp/edgemind-audio.sock`
- Classifier: `/tmp/edgemind-classifier.sock`

Socket paths can be configured in `config/edgemind.yaml`.
