#!/bin/bash
# EdgeMind setup script for Raspberry Pi

set -e

echo "EdgeMind Setup Script"
echo "===================="

# Check if running on Raspberry Pi
if [ ! -f /proc/device-tree/model ]; then
    echo "Warning: Not running on Raspberry Pi"
fi

# Install system dependencies
echo "Installing system dependencies..."
sudo apt-get update
sudo apt-get install -y \
    build-essential cmake pkg-config \
    protobuf-compiler libprotobuf-dev \
    libgrpc++-dev protobuf-compiler-grpc \
    python3-dev python3-venv python3-pip \
    portaudio19-dev libsqlite3-dev \
    golang-1.21 git

# Create directories
echo "Creating directories..."
sudo mkdir -p /opt/edgemind/models
sudo mkdir -p /var/lib/edgemind
sudo mkdir -p /var/log/edgemind
sudo mkdir -p /etc/edgemind

# Set permissions
sudo chown -R $USER:$USER /opt/edgemind
sudo chown -R $USER:$USER /var/lib/edgemind
sudo chown -R $USER:$USER /var/log/edgemind

# Clone llama.cpp
echo "Setting up llama.cpp..."
if [ ! -d "cpp/third_party/llama.cpp" ]; then
    cd cpp/third_party
    git clone https://github.com/ggerganov/llama.cpp.git
    cd llama.cpp
    mkdir -p build && cd build
    cmake .. -DLLAMA_CUBLAS=OFF -DLLAMA_METAL=OFF
    make -j4
    cd ../../../..
fi

# Generate protocol buffers
echo "Generating protocol buffers..."
make proto

# Build all components
echo "Building all components..."
make all

echo ""
echo "Setup complete!"
echo ""
echo "Next steps:"
echo "1. Download models to /opt/edgemind/models/"
echo "2. Copy config/default.yaml to config/edgemind.yaml and customize"
echo "3. Run services with: make run"
