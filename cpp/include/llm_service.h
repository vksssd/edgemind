#pragma once

#include <memory>
#include "llm_engine.grpc.pb.h"
#include "paged_attention.h"
#include "batch_scheduler.h"
#include "speculative_decoder.h"
#include "model_loader.h"

namespace edgemind {

// gRPC service implementation for LLM engine
class LLMServiceImpl final : public llm::LLMEngine::Service {
public:
    LLMServiceImpl();
    ~LLMServiceImpl() override = default;
    
    // Load models (Llama-3-8B and Llama-160M draft model)
    bool load_models(const std::string& llm_model_path, 
                     const std::string& llm_checksum,
                     const std::string& draft_model_path,
                     const std::string& draft_checksum);
    
    // Enable or disable speculative decoding based on memory pressure
    // Requirement 2.5: Disable when memory exceeds 5.5GB
    void update_memory_pressure(uint64_t current_memory_bytes);
    
    // Get current memory usage in bytes
    uint64_t get_memory_usage() const;
    
    grpc::Status Generate(
        grpc::ServerContext* context,
        const llm::GenerateRequest* request,
        grpc::ServerWriter<llm::GenerateResponse>* writer) override;
    
    grpc::Status GetStats(
        grpc::ServerContext* context,
        const llm::StatsRequest* request,
        llm::StatsResponse* response) override;
    
    grpc::Status EvictCache(
        grpc::ServerContext* context,
        const llm::EvictRequest* request,
        llm::EvictResponse* response) override;
    
private:
    std::unique_ptr<PagedAttentionManager> paged_attention_;
    std::unique_ptr<BatchScheduler> batch_scheduler_;
    std::unique_ptr<SpeculativeDecoder> speculative_decoder_;
    std::unique_ptr<ModelLoader> model_loader_;
    
    // Loaded models
    std::unique_ptr<LoadedModel> llm_model_;      // Llama-3-8B (4-bit GPTQ)
    std::unique_ptr<LoadedModel> draft_model_;    // Llama-160M (8-bit)
    
    // Memory pressure threshold (5.5GB per Requirement 2.5)
    static constexpr uint64_t MEMORY_PRESSURE_THRESHOLD = 5500ULL * 1024 * 1024;
    uint64_t current_memory_usage_;
};

}  // namespace edgemind
