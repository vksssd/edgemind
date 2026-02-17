# EdgeMind Simple Chatbot Demo

A minimal working chatbot demonstrating the EdgeMind LLM engine core components.

## Status: ✅ Working Skeleton

The chatbot successfully builds and runs, demonstrating:

✅ **Paged Attention Manager** - Memory-efficient KV cache with 256KB pages
✅ **Batch Scheduler** - 4 concurrent slots with FIFO queueing  
✅ **Speculative Decoder** - Draft model prediction framework
✅ **Memory Management** - Adaptive feature disabling under pressure
✅ **Component Integration** - All core pieces working together

## Quick Start

### Build

```bash
./scripts/build_chatbot.sh
```

### Run

```bash
./cpp/build_chatbot/edgemind_chatbot
```

### Usage

```
You: Hello!
Bot: I understand you said: "Hello!". This is a demo response...

You: stats
=== System Stats ===
Memory: 0.00 MB
Active slots: 0/4
Speculative decoding: ON
Acceptance rate: 0%
===================

You: quit
Goodbye!
```

## Architecture

```
SimpleChatbot
├── PagedAttentionManager (5GB budget)
├── BatchScheduler (4 slots)
├── SpeculativeDecoder (enabled)
└── generate_response()
    ├── Allocate slot
    ├── Process query
    ├── Check memory pressure
    └── Free slot
```

## Current State: Demo/Skeleton

This is a **working skeleton** that validates infrastructure:

✅ Component initialization
✅ Slot allocation/deallocation
✅ Memory pressure detection
✅ Statistics tracking
✅ All 72+ unit tests passing

❌ No actual LLM inference (returns mock responses)
❌ No real tokenization
❌ No model files loaded
❌ No gRPC server

## Next Steps to Production

To make this production-ready with real LLM inference:

### 1. Add Real llama.cpp Integration

```bash
# Clone llama.cpp
cd cpp/third_party
git clone https://github.com/ggerganov/llama.cpp
cd llama.cpp
make

# Update CMakeLists to link against llama.cpp
```

### 2. Download Model Files

```bash
# Download Llama-3-8B (4-bit GPTQ)
# Download Llama-160M (8-bit) for draft model
# Place in /opt/edgemind/models/
```

### 3. Replace Mock Functions

Update `model_loader.cpp`, `speculative_decoder.cpp` to use real llama.cpp:
- Load actual model files
- Implement real tokenization
- Run actual inference

### 4. Add gRPC Server (Optional)

For remote access, implement the gRPC service in `llm_service.cpp`

### 5. Add Python/Go Layers

- Classification models (FastText, DistilBERT)
- Orchestrator for pipeline routing
- Audio interface (Whisper, Piper)

## Testing

The chatbot validates:
- Component initialization
- Slot allocation/deallocation
- Memory pressure detection
- Statistics tracking

All 72+ unit tests pass for individual components.

## Requirements Validated

This demo validates implementation of:
- ✅ Requirement 6.4: 256KB page blocks
- ✅ Requirement 6.5: Page deallocation <10ms
- ✅ Requirement 11.1-11.3: Slot-based batching
- ✅ Requirement 2.5: Memory pressure adaptation
- ✅ Component integration

## Files

- `cpp/src/simple_chatbot.cpp` - Main chatbot implementation
- `cpp/CMakeLists_chatbot.txt` - Build configuration
- `scripts/build_chatbot.sh` - Build script
- `cpp/include/llama_mock.h` - Mock llama.cpp for testing

## What's Working vs What's Needed

| Component | Status | Notes |
|-----------|--------|-------|
| Paged Attention | ✅ Working | Memory management ready |
| Batch Scheduler | ✅ Working | 4 slots, FIFO queueing |
| Speculative Decoder | ✅ Framework | Needs real draft model |
| Model Loader | ✅ Framework | Needs llama.cpp integration |
| Tokenization | ❌ Missing | Need llama.cpp tokenizer |
| LLM Inference | ❌ Missing | Need llama.cpp integration |
| Model Files | ❌ Missing | Need to download models |

## License

Part of the EdgeMind Embedded AI Assistant project.
