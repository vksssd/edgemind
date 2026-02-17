#!/bin/bash
# Install system dependencies for EdgeMind

set -e

echo "Installing EdgeMind system dependencies..."

# Detect OS
if [ -f /etc/os-release ]; then
    . /etc/os-release
    OS=$ID
else
    echo "Cannot detect OS"
    exit 1
fi

case $OS in
    raspbian|debian|ubuntu)
        sudo apt-get update
        sudo apt-get install -y \
            build-essential cmake pkg-config \
            protobuf-compiler libprotobuf-dev \
            libgrpc++-dev protobuf-compiler-grpc \
            python3-dev python3-venv python3-pip \
            portaudio19-dev libsqlite3-dev \
            golang-1.21 git
        ;;
    alpine)
        sudo apk add --no-cache \
            build-base cmake pkgconfig \
            protobuf-dev grpc-dev \
            python3-dev py3-pip \
            portaudio-dev sqlite-dev \
            go git
        ;;
    *)
        echo "Unsupported OS: $OS"
        exit 1
        ;;
esac

echo "Dependencies installed successfully"
