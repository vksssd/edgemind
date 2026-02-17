#!/bin/bash

# Build script for EdgeMind Simple Chatbot

set -e

echo "Building EdgeMind Simple Chatbot..."
echo ""

# Create build directory
BUILD_DIR="cpp/build_chatbot"
mkdir -p "$BUILD_DIR"

# Copy CMakeLists to build directory
cp cpp/CMakeLists_chatbot.txt "$BUILD_DIR/CMakeLists.txt"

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
echo "Run the chatbot with:"
echo "  ./cpp/build_chatbot/edgemind_chatbot"
echo ""
