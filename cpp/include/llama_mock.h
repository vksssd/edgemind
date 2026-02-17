#pragma once

// Mock llama.cpp types for testing without full library
// This allows compilation and testing of the EdgeMind infrastructure
// Replace with real llama.cpp when ready for production

#include <cstdint>

// Mock llama.cpp structures
struct llama_model {
    void* data;
};

struct llama_context {
    void* data;
};

struct llama_model_params {
    bool use_mmap;
    bool use_mlock;
    int n_gpu_layers;
};

struct llama_context_params {
    int n_ctx;
    int n_batch;
    int n_threads;
    bool embeddings;
};

// Mock llama.cpp functions
inline void llama_backend_init() {
    // Mock: no-op
}

inline llama_model_params llama_model_default_params() {
    llama_model_params params;
    params.use_mmap = true;
    params.use_mlock = false;
    params.n_gpu_layers = 0;
    return params;
}

inline llama_context_params llama_context_default_params() {
    llama_context_params params;
    params.n_ctx = 4096;
    params.n_batch = 512;
    params.n_threads = 2;
    params.embeddings = false;
    return params;
}

inline llama_model* llama_load_model_from_file(const char* path, llama_model_params params) {
    // Mock: return dummy model
    // In real implementation, this loads the actual model file
    return nullptr;  // Return nullptr to simulate "model not found" for demo
}

inline llama_context* llama_new_context_with_model(llama_model* model, llama_context_params params) {
    // Mock: return dummy context
    return nullptr;
}

inline void llama_free(llama_context* ctx) {
    // Mock: no-op
}

inline void llama_free_model(llama_model* model) {
    // Mock: no-op
}
