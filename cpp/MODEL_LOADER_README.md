# Model Loader Implementation

## Overview

This implementation provides model loading functionality for the EdgeMind LLM Engine with support for:
- GPTQ quantization (4-bit and 8-bit)
- SHA256 checksum verification
- Memory-mapped model loading
- Integration with llama.cpp

## Components

### ModelLoader Class

Located in `include/model_loader.h` and `src/model_loader.cpp`.

**Key Features:**
- Load models with specified quantization levels (Q4_0 for 4-bit, Q8_0 for 8-bit)
- Verify model file integrity using SHA256 checksums
- Support memory-mapped loading to reduce RAM usage
- Configure context length and batch size per model

**Usage Example:**

```cpp
#include "model_loader.h"

ModelLoader loader;

// Configure Llama-3-8B with 4-bit GPTQ quantization
ModelConfig llm_config;
llm_config.model_path = "/opt/edgemind/models/llama-3-8b-q4.gguf";
llm_config.quantization = QuantizationType::Q4_0;
llm_config.checksum = "abc123...";  // SHA256 checksum
llm_config.use_mmap = true;
llm_config.context_length = 4096;
llm_config.batch_size = 512;

auto model = loader.load_model(llm_config);
if (model.has_value()) {
    // Model loaded successfully
    // Use model->model and model->context for inference
}
```

### Integration with LLM Service

The `LLMServiceImpl` class now includes a `load_models()` method that loads both:
1. **Llama-3-8B** - Main LLM with 4-bit GPTQ quantization
2. **Llama-160M** - Draft model for speculative decoding with 8-bit quantization

**Configuration via Environment Variables:**
- `EDGEMIND_LLM_MODEL_PATH` - Path to Llama-3-8B model file
- `EDGEMIND_LLM_CHECKSUM` - SHA256 checksum for Llama-3-8B
- `EDGEMIND_DRAFT_MODEL_PATH` - Path to Llama-160M model file
- `EDGEMIND_DRAFT_CHECKSUM` - SHA256 checksum for Llama-160M

## Checksum Verification

The implementation includes robust checksum verification:

1. **Computation**: SHA256 hash is computed for the entire model file
2. **Verification**: Computed hash is compared against expected checksum
3. **Failure Handling**: Loading aborts if checksums don't match
4. **Optional**: Empty checksum string skips verification (for development)

**Computing Checksums:**

```bash
# On Linux/macOS
sha256sum model.gguf

# On macOS
shasum -a 256 model.gguf
```

## Memory-Mapped Loading

When `use_mmap = true`, the model weights are memory-mapped rather than loaded into RAM:

**Benefits:**
- Reduces RAM usage significantly
- Faster startup time
- OS manages paging automatically
- Essential for embedded systems with limited RAM

**Requirements:**
- Model file must remain accessible during inference
- File system must support mmap operations

## Testing

Unit tests are provided in `test_model_loader.cpp`:

**Build and Run Tests:**

```bash
cd cpp/build_model_loader_test
cmake -DCMAKE_BUILD_TYPE=Release .
cmake --build . --config Release
./test_model_loader
```

**Test Coverage:**
- ✓ Checksum computation
- ✓ Checksum verification (correct, incorrect, empty)
- ✓ Model configuration (Q4_0 and Q8_0)
- ✓ Checksum mismatch handling during load

## Requirements Satisfied

This implementation satisfies the following requirements from the design document:

- **Requirement 12.1**: Load Llama-3-8B model with 4-bit GPTQ quantization
- **Requirement 12.2**: Load Llama-160M draft model with 8-bit quantization
- **Requirement 12.4**: Verify checksum integrity on model loading
- **Requirement 12.7**: Memory-map weight files to reduce RAM usage

## Dependencies

- **OpenSSL**: For SHA256 checksum computation
- **llama.cpp**: For model loading and inference (optional for testing with mock)

## Future Enhancements

Potential improvements for production deployment:

1. **Retry Logic**: Implement exponential backoff for transient failures
2. **Progress Reporting**: Add callbacks for large model loading progress
3. **Partial Loading**: Support loading model layers incrementally
4. **Compression**: Support compressed model files (gzip, zstd)
5. **Validation**: Verify model architecture matches expected configuration
