# Third-Party Dependencies

## llama.cpp

This directory should contain the llama.cpp library for LLM inference.

To set up:

```bash
cd cpp/third_party
git clone https://github.com/ggerganov/llama.cpp.git
cd llama.cpp
mkdir build && cd build
cmake .. -DLLAMA_CUBLAS=OFF -DLLAMA_METAL=OFF
make -j4
```

For Raspberry Pi with ARM NEON optimizations:
```bash
cmake .. -DLLAMA_CUBLAS=OFF -DLLAMA_METAL=OFF -DCMAKE_C_FLAGS="-march=armv8-a+simd"
```
