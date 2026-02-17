#!/usr/bin/env python3
"""Setup script for EdgeMind Python interface."""

from setuptools import setup, find_packages

setup(
    name="edgemind-interface",
    version="1.0.0",
    description="EdgeMind Embedded AI Assistant - Python Interface",
    author="EdgeMind Team",
    packages=find_packages(where="src"),
    package_dir={"": "src"},
    python_requires=">=3.9",
    install_requires=[
        "grpcio>=1.60.0",
        "grpcio-tools>=1.60.0",
        "protobuf>=4.25.2",
        "transformers>=4.36.2",
        "torch>=2.1.2",
        "fasttext-wheel>=0.9.2",
        "openai-whisper>=20231117",
        "piper-tts>=1.2.0",
        "pyaudio>=0.2.14",
        "numpy>=1.26.3",
        "scipy>=1.11.4",
        "speexdsp-python>=0.1.2",
        "pyyaml>=6.0.1",
    ],
    entry_points={
        "console_scripts": [
            "edgemind-audio=edgemind.audio.server:main",
            "edgemind-classifier=edgemind.classifier.server:main",
        ],
    },
)
