#include "model_loader.h"
#include <fstream>
#include <sstream>
#include <iomanip>
#include <iostream>
#include <cstring>
#include <openssl/sha.h>

// llama.cpp includes - use mock if not available
#ifdef HAVE_LLAMA_CPP
#include "llama.h"
#else
#include "llama_mock.h"
#endif

namespace edgemind {

// LoadedModel implementation
LoadedModel::LoadedModel(llama_model* m, llama_context* c, const ModelConfig& cfg)
    : model(m), context(c), config(cfg) {}

LoadedModel::~LoadedModel() {
    if (context) {
        llama_free(context);
        context = nullptr;
    }
    if (model) {
        llama_free_model(model);
        model = nullptr;
    }
}

LoadedModel::LoadedModel(LoadedModel&& other) noexcept
    : model(other.model), context(other.context), config(std::move(other.config)) {
    other.model = nullptr;
    other.context = nullptr;
}

LoadedModel& LoadedModel::operator=(LoadedModel&& other) noexcept {
    if (this != &other) {
        // Clean up existing resources
        if (context) llama_free(context);
        if (model) llama_free_model(model);
        
        // Move from other
        model = other.model;
        context = other.context;
        config = std::move(other.config);
        
        // Nullify other
        other.model = nullptr;
        other.context = nullptr;
    }
    return *this;
}

// ModelLoader implementation
void ModelLoader::initialize_backend() {
    if (!backend_initialized_) {
        llama_backend_init();
        backend_initialized_ = true;
        std::cout << "[ModelLoader] llama.cpp backend initialized" << std::endl;
    }
}

std::string ModelLoader::compute_checksum(const std::string& file_path) {
    std::ifstream file(file_path, std::ios::binary);
    if (!file) {
        std::cerr << "[ModelLoader] Failed to open file for checksum: " << file_path << std::endl;
        return "";
    }
    
    SHA256_CTX sha256;
    SHA256_Init(&sha256);
    
    constexpr size_t buffer_size = 8192;
    char buffer[buffer_size];
    
    while (file.read(buffer, buffer_size) || file.gcount() > 0) {
        SHA256_Update(&sha256, buffer, file.gcount());
    }
    
    unsigned char hash[SHA256_DIGEST_LENGTH];
    SHA256_Final(hash, &sha256);
    
    // Convert to hex string
    std::ostringstream oss;
    for (int i = 0; i < SHA256_DIGEST_LENGTH; ++i) {
        oss << std::hex << std::setw(2) << std::setfill('0') << static_cast<int>(hash[i]);
    }
    
    return oss.str();
}

bool ModelLoader::verify_checksum(const std::string& model_path, const std::string& expected_checksum) {
    if (expected_checksum.empty()) {
        std::cout << "[ModelLoader] No checksum provided, skipping verification" << std::endl;
        return true;
    }
    
    std::cout << "[ModelLoader] Computing checksum for: " << model_path << std::endl;
    std::string actual_checksum = compute_checksum(model_path);
    
    if (actual_checksum.empty()) {
        std::cerr << "[ModelLoader] Failed to compute checksum" << std::endl;
        return false;
    }
    
    bool match = (actual_checksum == expected_checksum);
    if (match) {
        std::cout << "[ModelLoader] Checksum verified successfully" << std::endl;
    } else {
        std::cerr << "[ModelLoader] Checksum mismatch!" << std::endl;
        std::cerr << "  Expected: " << expected_checksum << std::endl;
        std::cerr << "  Actual:   " << actual_checksum << std::endl;
    }
    
    return match;
}

llama_model_params ModelLoader::create_model_params(const ModelConfig& config) {
    llama_model_params params = llama_model_default_params();
    
    // Enable memory-mapped loading if requested
    params.use_mmap = config.use_mmap;
    
    // Disable memory locking (not suitable for embedded systems)
    params.use_mlock = false;
    
    // Set GPU layers to 0 (CPU-only for Raspberry Pi)
    params.n_gpu_layers = 0;
    
    return params;
}

llama_context_params ModelLoader::create_context_params(const ModelConfig& config) {
    llama_context_params params = llama_context_default_params();
    
    // Set context length
    params.n_ctx = config.context_length;
    
    // Set batch size
    params.n_batch = config.batch_size;
    
    // Set thread count (use 2 cores for inference, leaving 2 for other tasks)
    params.n_threads = 2;
    
    // Disable embeddings mode
    params.embeddings = false;
    
    return params;
}

std::optional<LoadedModel> ModelLoader::load_model(const ModelConfig& config) {
    initialize_backend();
    
    std::cout << "[ModelLoader] Loading model: " << config.model_path << std::endl;
    std::cout << "[ModelLoader] Quantization: " 
              << (config.quantization == QuantizationType::Q4_0 ? "Q4_0 (4-bit)" : "Q8_0 (8-bit)") 
              << std::endl;
    std::cout << "[ModelLoader] Memory-mapped: " << (config.use_mmap ? "yes" : "no") << std::endl;
    
    // Verify checksum if provided
    if (!config.checksum.empty()) {
        if (!verify_checksum(config.model_path, config.checksum)) {
            std::cerr << "[ModelLoader] Checksum verification failed, aborting load" << std::endl;
            return std::nullopt;
        }
    }
    
    // Create model parameters
    llama_model_params model_params = create_model_params(config);
    
    // Load the model
    llama_model* model = llama_load_model_from_file(config.model_path.c_str(), model_params);
    if (!model) {
        std::cerr << "[ModelLoader] Failed to load model from: " << config.model_path << std::endl;
        return std::nullopt;
    }
    
    std::cout << "[ModelLoader] Model loaded successfully" << std::endl;
    
    // Create context parameters
    llama_context_params ctx_params = create_context_params(config);
    
    // Create context
    llama_context* context = llama_new_context_with_model(model, ctx_params);
    if (!context) {
        std::cerr << "[ModelLoader] Failed to create context" << std::endl;
        llama_free_model(model);
        return std::nullopt;
    }
    
    std::cout << "[ModelLoader] Context created successfully" << std::endl;
    std::cout << "[ModelLoader] Context length: " << config.context_length << std::endl;
    std::cout << "[ModelLoader] Batch size: " << config.batch_size << std::endl;
    
    return LoadedModel(model, context, config);
}

}  // namespace edgemind
