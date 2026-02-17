#pragma once

#include <string>
#include <memory>
#include <optional>
#include <cstdint>

// Forward declarations for llama.cpp types
struct llama_model;
struct llama_context;
struct llama_model_params;
struct llama_context_params;

namespace edgemind {

// Quantization types supported
enum class QuantizationType {
    Q4_0,  // 4-bit GPTQ quantization
    Q8_0   // 8-bit quantization
};

// Model configuration
struct ModelConfig {
    std::string model_path;
    QuantizationType quantization;
    std::string checksum;  // Expected SHA256 checksum
    bool use_mmap;         // Use memory-mapped loading
    int context_length;
    int batch_size;
};

// Loaded model handle
struct LoadedModel {
    llama_model* model;
    llama_context* context;
    ModelConfig config;
    
    ~LoadedModel();
    LoadedModel(const LoadedModel&) = delete;
    LoadedModel& operator=(const LoadedModel&) = delete;
    LoadedModel(LoadedModel&&) noexcept;
    LoadedModel& operator=(LoadedModel&&) noexcept;
    
private:
    friend class ModelLoader;
    LoadedModel(llama_model* m, llama_context* c, const ModelConfig& cfg);
};

// Model loader with checksum verification and memory-mapped loading
class ModelLoader {
public:
    ModelLoader() = default;
    ~ModelLoader() = default;
    
    // Load a model with the specified configuration
    // Returns nullopt if loading fails (checksum mismatch, file not found, etc.)
    std::optional<LoadedModel> load_model(const ModelConfig& config);
    
    // Verify checksum of a model file
    // Returns true if checksum matches, false otherwise
    bool verify_checksum(const std::string& model_path, const std::string& expected_checksum);
    
    // Compute SHA256 checksum of a file
    std::string compute_checksum(const std::string& file_path);
    
private:
    // Initialize llama.cpp backend (called once)
    void initialize_backend();
    
    // Create model parameters based on configuration
    llama_model_params create_model_params(const ModelConfig& config);
    
    // Create context parameters based on configuration
    llama_context_params create_context_params(const ModelConfig& config);
    
    bool backend_initialized_ = false;
};

}  // namespace edgemind
