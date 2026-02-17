# Quick Start: Real LLM Chatbot

## TL;DR

```bash
# 1. Download a model (choose one)
mkdir -p models && cd models

# TinyLlama 1.1B (~637MB) - Fast, good for testing
wget https://huggingface.co/TheBloke/TinyLlama-1.1B-Chat-v1.0-GGUF/resolve/main/tinyllama-1.1b-chat-v1.0.Q4_K_M.gguf

# OR Phi-3 Mini (~2.3GB) - Better quality
wget https://huggingface.co/microsoft/Phi-3-mini-4k-instruct-gguf/resolve/main/Phi-3-mini-4k-instruct-q4.gguf

cd ..

# 2. Run the chatbot
./cpp/build_llm_chatbot/edgemind_llm_chatbot models/tinyllama-1.1b-chat-v1.0.Q4_K_M.gguf
```

## What You Get

✅ **Real AI responses** - Not mock text, actual LLM generation
✅ **Any GGUF model** - Works with Llama, Phi, Mistral, etc.
✅ **Fast inference** - Optimized with Metal/CUDA acceleration
✅ **Easy to use** - Just download a model and run

## Example Session

```
╔════════════════════════════════════════╗
║   EdgeMind Embedded AI Assistant      ║
║   Real LLM Chatbot                    ║
╚════════════════════════════════════════╝

Initializing EdgeMind Chatbot with real LLM...
Loading model from: models/tinyllama-1.1b-chat-v1.0.Q4_K_M.gguf
✓ Model loaded successfully
✓ Context created
✓ Context size: 2048 tokens
✓ Batch size: 512
✓ Sampler initialized

Chatbot ready! Type your messages (or 'quit' to exit, 'stats' for system info)

You: What is the capital of France?
[LLM] Processing query...
[LLM] Prompt tokenized: 15 tokens
[LLM] Generating response...
..........
[LLM] Generated 23 tokens
Bot: The capital of France is Paris.

You: Tell me a joke
[LLM] Processing query...
[LLM] Prompt tokenized: 10 tokens
[LLM] Generating response...
....................
[LLM] Generated 45 tokens
Bot: Why don't scientists trust atoms? Because they make up everything!

You: stats
=== System Stats ===
Model: Loaded
Context: Active
Vocab size: 32000
===================

You: quit
Goodbye!
```

## Model Recommendations

### For Testing (Fast)
- **TinyLlama 1.1B Q4** (~637MB)
  - Speed: ⚡⚡⚡⚡⚡
  - Quality: ⭐⭐⭐
  - Best for: Quick testing, development

### For Quality (Balanced)
- **Phi-3 Mini Q4** (~2.3GB)
  - Speed: ⚡⚡⚡⚡
  - Quality: ⭐⭐⭐⭐⭐
  - Best for: Production use, good responses

### For Best Quality (Slow)
- **Llama-3-8B Q4** (~4.5GB)
  - Speed: ⚡⚡⚡
  - Quality: ⭐⭐⭐⭐⭐
  - Best for: High-quality responses, research

## Troubleshooting

**"Failed to load model"**
- Check the model path is correct
- Ensure the file downloaded completely
- Verify it's a GGUF format file

**"Slow generation"**
- Use a smaller model (TinyLlama)
- Reduce context size in code
- Enable GPU acceleration

**"Out of memory"**
- Use more quantized model (Q4 instead of Q8)
- Close other applications
- Use smaller model

## What's Next?

After testing the chatbot, you can:

1. **Continue with MVP tasks** - Add Python classifiers, Graph-RAG, orchestrator
2. **Enhance the chatbot** - Add speculative decoding, batch processing
3. **Integrate components** - Connect to paged attention, batch scheduler
4. **Add gRPC** - Enable remote access and multi-client support

## Files Created

- ✅ `cpp/src/simple_chatbot_llm.cpp` - Real LLM chatbot
- ✅ `cpp/CMakeLists_llm_chatbot.txt` - Build config
- ✅ `scripts/build_llm_chatbot.sh` - Build script
- ✅ `cpp/third_party/llama.cpp/` - llama.cpp library (built)
- ✅ `cpp/build_llm_chatbot/edgemind_llm_chatbot` - Executable (ready)
- ✅ `README_LLM_CHATBOT.md` - Full documentation
- ✅ `LLM_INTEGRATION_SUMMARY.md` - What we accomplished

## Success! 🎉

You now have a **fully functional AI chatbot** with real LLM inference. Just download a model and start chatting!
