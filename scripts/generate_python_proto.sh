#!/bin/bash
# Generate Python protobuf files manually

set -e

echo "Generating Python protobuf files..."

# Create output directory
mkdir -p python/src/edgemind/proto

# Generate using protoc directly (without grpcio-tools)
# This requires protoc to be installed on the system

if ! command -v protoc &> /dev/null; then
    echo "Error: protoc not found. Please install protobuf compiler."
    echo "On macOS: brew install protobuf"
    echo "On Ubuntu: sudo apt-get install protobuf-compiler"
    exit 1
fi

# Generate Python files
protoc -I proto \
    --python_out=python/src/edgemind/proto \
    proto/classifier.proto \
    proto/llm_engine.proto \
    proto/orchestrator.proto \
    proto/audio.proto

echo "Python protobuf files generated successfully"
echo "Note: gRPC stubs require grpcio-tools, which may not be compatible with Python 3.14"
echo "For now, the server implementation uses conditional imports"
