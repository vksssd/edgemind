#!/bin/bash

# Build script for EdgeMind LLM Chatbot with real llama.cpp inference

set -e

echo "Building EdgeMind LLM Chatbot..."
echo ""

# Check if llama.cpp is built
if [ ! -f "cpp/third_party/llama.cpp/build/bin/libllama.dylib" ] && [ ! -f "cpp/third_party/llama.cpp/build/bin/libllama.so" ]; then
    echo "Error: llama.cpp not found or not built"
    echo "Please build llama.cpp first:"
    echo "  cd cpp/third_party/llama.cpp"
    echo "  mkdir -p build && cd build"
    echo "  cmake .. -DCMAKE_BUILD_TYPE=Release"
    echo "  make -j4"
    exit 1
fi

# Create build directory
BUILD_DIR="cpp/build_llm_chatbot"
mkdir -p "$BUILD_DIR"

# Copy CMakeLists to build directory
cp cpp/CMakeLists_llm_chatbot.txt "$BUILD_DIR/CMakeLists.txt"

cd "$BUILD_DIR"

# Configure with CMake
echo "Configuring..."
cmake -DCMAKE_BUILD_TYPE=Release .

# Build
echo "Building..."
cmake --build . --config Release

echo ""
echo "✓ Build complete!"
echo ""
echo "Download a model (e.g., TinyLlama 1.1B):"
echo "  mkdir -p models"
echo "  cd models"
echo "  wget https://huggingface.co/TheBloke/TinyLlama-1.1B-Chat-v1.0-GGUF/resolve/main/tinyllama-1.1b-chat-v1.0.Q4_K_M.gguf"
echo ""
echo "Run the chatbot with:"
echo "  ./cpp/build_llm_chatbot/edgemind_llm_chatbot models/tinyllama-1.1b-chat-v1.0.Q4_K_M.gguf"
echo ""
