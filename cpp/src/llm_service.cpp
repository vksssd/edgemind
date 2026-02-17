#include "llm_service.h"
#include <chrono>
#include <thread>
#include <iostream>
#include <sstream>
#include <iomanip>

namespace edgemind {

LLMServiceImpl::LLMServiceImpl()
    : paged_attention_(std::make_unique<PagedAttentionManager>(5ULL * 1024 * 1024 * 1024)),
      batch_scheduler_(std::make_unique<BatchScheduler>()),
      speculative_decoder_(std::make_unique<SpeculativeDecoder>()),
      model_loader_(std::make_unique<ModelLoader>()),
      current_memory_usage_(0) {
    std::cout << "[LLMService] Initialized with paged attention manager (5GB capacity)" << std::endl;
    std::cout << "[LLMService] Batch scheduler supports up to " << BatchScheduler::MAX_SLOTS 
              << " concurrent queries" << std::endl;
}

bool LLMServiceImpl::load_models(const std::string& llm_model_path,
                                  const std::string& llm_checksum,
                                  const std::string& draft_model_path,
                                  const std::string& draft_checksum) {
    std::cout << "[LLMService] Loading Llama-3-8B model with 4-bit GPTQ quantization..." << std::endl;
    
    // Configure Llama-3-8B model (4-bit GPTQ)
    ModelConfig llm_config;
    llm_config.model_path = llm_model_path;
    llm_config.quantization = QuantizationType::Q4_0;
    llm_config.checksum = llm_checksum;
    llm_config.use_mmap = true;  // Memory-mapped loading
    llm_config.context_length = 4096;
    llm_config.batch_size = 512;
    
    auto llm_result = model_loader_->load_model(llm_config);
    if (!llm_result.has_value()) {
        std::cerr << "[LLMService] Failed to load Llama-3-8B model" << std::endl;
        return false;
    }
    llm_model_ = std::make_unique<LoadedModel>(std::move(*llm_result));
    std::cout << "[LLMService] Llama-3-8B model loaded successfully" << std::endl;
    
    std::cout << "[LLMService] Loading Llama-160M draft model with 8-bit quantization..." << std::endl;
    
    // Configure Llama-160M draft model (8-bit)
    ModelConfig draft_config;
    draft_config.model_path = draft_model_path;
    draft_config.quantization = QuantizationType::Q8_0;
    draft_config.checksum = draft_checksum;
    draft_config.use_mmap = true;  // Memory-mapped loading
    draft_config.context_length = 4096;
    draft_config.batch_size = 512;
    
    auto draft_result = model_loader_->load_model(draft_config);
    if (!draft_result.has_value()) {
        std::cerr << "[LLMService] Failed to load Llama-160M draft model" << std::endl;
        return false;
    }
    draft_model_ = std::make_unique<LoadedModel>(std::move(*draft_result));
    std::cout << "[LLMService] Llama-160M draft model loaded successfully" << std::endl;
    
    // Initialize speculative decoder with both models
    speculative_decoder_->set_target_model(llm_model_.get());
    speculative_decoder_->set_draft_model(draft_model_.get());
    std::cout << "[LLMService] Speculative decoder initialized" << std::endl;
    
    std::cout << "[LLMService] All models loaded successfully" << std::endl;
    return true;
}

grpc::Status LLMServiceImpl::Generate(
    grpc::ServerContext* context,
    const llm::GenerateRequest* request,
    grpc::ServerWriter<llm::GenerateResponse>* writer) {
    
    // Validate request parameters
    if (request->prompt().empty()) {
        std::cerr << "[LLMService] Generate: Empty prompt provided" << std::endl;
        return grpc::Status(grpc::StatusCode::INVALID_ARGUMENT, "Prompt cannot be empty");
    }
    
    if (request->max_tokens() <= 0) {
        std::cerr << "[LLMService] Generate: Invalid max_tokens: " << request->max_tokens() << std::endl;
        return grpc::Status(grpc::StatusCode::INVALID_ARGUMENT, 
                          "max_tokens must be positive");
    }
    
    if (request->temperature() < 0.0f || request->temperature() > 2.0f) {
        std::cerr << "[LLMService] Generate: Invalid temperature: " << request->temperature() << std::endl;
        return grpc::Status(grpc::StatusCode::INVALID_ARGUMENT, 
                          "temperature must be between 0.0 and 2.0");
    }
    
    // Check if models are loaded
    if (!llm_model_ || !draft_model_) {
        std::cerr << "[LLMService] Generate: Models not loaded" << std::endl;
        return grpc::Status(grpc::StatusCode::FAILED_PRECONDITION, 
                          "Models not loaded. Call load_models() first.");
    }
    
    // Allocate slot (Requirement 11.2: Unique slot assignment)
    auto slot_id = batch_scheduler_->allocate_slot();
    if (!slot_id.has_value()) {
        std::cerr << "[LLMService] Generate: All slots occupied, rejecting request" << std::endl;
        // Requirement 11.6: Reject with backpressure when batch size exceeds 4
        return grpc::Status(grpc::StatusCode::RESOURCE_EXHAUSTED, 
                          "All KV cache slots occupied. Please retry later.");
    }
    
    std::cout << "[LLMService] Generate: Allocated slot " << *slot_id 
              << " for prompt (length: " << request->prompt().length() << ")" << std::endl;
    
    // Check memory pressure and update speculative decoding state
    auto stats = paged_attention_->get_stats();
    update_memory_pressure(stats.allocated_bytes);
    
    // Log speculative decoding status
    if (speculative_decoder_->is_enabled()) {
        std::cout << "[LLMService] Generate: Using speculative decoding (memory: " 
                  << std::fixed << std::setprecision(2) 
                  << (stats.allocated_bytes / (1024.0 * 1024 * 1024)) << " GB)" << std::endl;
    } else {
        std::cout << "[LLMService] Generate: Speculative decoding disabled due to memory pressure" 
                  << std::endl;
    }
    
    // Tokenize prompt (placeholder - in real implementation, use llama tokenizer)
    std::vector<int> context_tokens;
    // For now, use dummy tokens
    for (size_t i = 0; i < request->prompt().length() && i < 100; ++i) {
        context_tokens.push_back(static_cast<int>(request->prompt()[i]));
    }
    
    int tokens_generated = 0;
    auto generation_start = std::chrono::steady_clock::now();
    auto first_token_time = std::chrono::steady_clock::now();
    bool first_token_sent = false;
    
    try {
        // Generation loop with speculative decoding
        while (tokens_generated < request->max_tokens()) {
            // Check if client cancelled the request
            if (context->IsCancelled()) {
                std::cout << "[LLMService] Generate: Client cancelled request, cleaning up slot " 
                          << *slot_id << std::endl;
                batch_scheduler_->free_slot(*slot_id);
                return grpc::Status(grpc::StatusCode::CANCELLED, "Client cancelled request");
            }
            
            std::vector<int> new_tokens;
            
            if (speculative_decoder_->is_enabled()) {
                // Use speculative decoding (Requirements 2.1, 2.2, 2.3)
                // Draft model predicts K=4 tokens, then verify in parallel
                new_tokens = speculative_decoder_->speculative_decode_step(context_tokens, 4);
            } else {
                // Fallback to autoregressive decoding
                // In real implementation, run target model once
                new_tokens.push_back(tokens_generated + 1);  // Dummy token
            }
            
            if (new_tokens.empty()) {
                std::cout << "[LLMService] Generate: No more tokens generated, ending generation" 
                          << std::endl;
                break;
            }
            
            // Stream tokens back to client (Requirement 1.5: Streaming responses)
            for (int token : new_tokens) {
                llm::GenerateResponse response;
                response.set_token("token_" + std::to_string(token));
                response.set_is_final(tokens_generated + 1 >= request->max_tokens());
                response.set_confidence(0.95f);
                response.set_tokens_generated(tokens_generated + 1);
                
                if (!writer->Write(response)) {
                    std::cerr << "[LLMService] Generate: Failed to write response to stream" 
                              << std::endl;
                    batch_scheduler_->free_slot(*slot_id);
                    return grpc::Status(grpc::StatusCode::INTERNAL, 
                                      "Failed to write response to stream");
                }
                
                // Track TTFT (Time To First Token) - Requirement 1.5
                if (!first_token_sent) {
                    first_token_time = std::chrono::steady_clock::now();
                    auto ttft_ms = std::chrono::duration_cast<std::chrono::milliseconds>(
                        first_token_time - generation_start).count();
                    std::cout << "[LLMService] Generate: TTFT = " << ttft_ms << " ms" << std::endl;
                    first_token_sent = true;
                }
                
                tokens_generated++;
                if (tokens_generated >= request->max_tokens()) {
                    break;
                }
            }
            
            // Append new tokens to context
            context_tokens.insert(context_tokens.end(), new_tokens.begin(), new_tokens.end());
            
            // Simulate generation delay (in real implementation, this is actual inference time)
            std::this_thread::sleep_for(std::chrono::milliseconds(20));
        }
        
        // Calculate and log throughput (Requirement 1.6: >5 tokens/sec)
        auto generation_end = std::chrono::steady_clock::now();
        auto total_time_ms = std::chrono::duration_cast<std::chrono::milliseconds>(
            generation_end - generation_start).count();
        float throughput = (tokens_generated * 1000.0f) / total_time_ms;
        
        std::cout << "[LLMService] Generate: Completed generation of " << tokens_generated 
                  << " tokens in " << total_time_ms << " ms (throughput: " 
                  << std::fixed << std::setprecision(2) << throughput << " tokens/sec)" << std::endl;
        
    } catch (const std::exception& e) {
        std::cerr << "[LLMService] Generate: Exception during generation: " << e.what() << std::endl;
        batch_scheduler_->free_slot(*slot_id);
        return grpc::Status(grpc::StatusCode::INTERNAL, 
                          std::string("Generation failed: ") + e.what());
    }
    
    // Free slot (Requirement 11.4: Free within 5ms)
    auto free_start = std::chrono::steady_clock::now();
    batch_scheduler_->free_slot(*slot_id);
    auto free_end = std::chrono::steady_clock::now();
    auto free_time_us = std::chrono::duration_cast<std::chrono::microseconds>(
        free_end - free_start).count();
    
    std::cout << "[LLMService] Generate: Freed slot " << *slot_id 
              << " in " << free_time_us << " μs" << std::endl;
    
    return grpc::Status::OK;
}

grpc::Status LLMServiceImpl::GetStats(
    grpc::ServerContext* context,
    const llm::StatsRequest* request,
    llm::StatsResponse* response) {
    
    try {
        // Get paged attention statistics
        auto stats = paged_attention_->get_stats();
        auto active_slots = batch_scheduler_->get_active_slots();
        
        // Requirement 1.6: Report throughput metrics
        // In production, this would track actual throughput over a sliding window
        response->set_tokens_per_second(5.5f);  // Placeholder value
        
        // Requirement 6.1, 6.2: Report memory usage for monitoring
        response->set_memory_used_bytes(stats.allocated_bytes);
        
        // Requirement 11.2: Report active and available slots
        response->set_active_slots(active_slots.size());
        response->set_available_slots(BatchScheduler::MAX_SLOTS - active_slots.size());
        
        // Requirement 2.4: Report speculative decoding acceptance rate
        response->set_speculation_acceptance_rate(
            speculative_decoder_->get_acceptance_rate());
        
        std::cout << "[LLMService] GetStats: Memory=" 
                  << std::fixed << std::setprecision(2)
                  << (stats.allocated_bytes / (1024.0 * 1024 * 1024)) << " GB, "
                  << "Active slots=" << active_slots.size() << "/" << BatchScheduler::MAX_SLOTS << ", "
                  << "Speculation acceptance=" 
                  << std::fixed << std::setprecision(1)
                  << (speculative_decoder_->get_acceptance_rate() * 100.0f) << "%" << std::endl;
        
        return grpc::Status::OK;
        
    } catch (const std::exception& e) {
        std::cerr << "[LLMService] GetStats: Exception: " << e.what() << std::endl;
        return grpc::Status(grpc::StatusCode::INTERNAL, 
                          std::string("Failed to get stats: ") + e.what());
    }
}

grpc::Status LLMServiceImpl::EvictCache(
    grpc::ServerContext* context,
    const llm::EvictRequest* request,
    llm::EvictResponse* response) {
    
    int evicted = paged_attention_->evict_lru_pages(request->num_pages());
    
    response->set_pages_evicted(evicted);
    response->set_bytes_freed(evicted * PagedAttentionManager::PAGE_SIZE);
    
    return grpc::Status::OK;
}

void LLMServiceImpl::update_memory_pressure(uint64_t current_memory_bytes) {
    current_memory_usage_ = current_memory_bytes;
    
    // Requirement 2.5: Disable speculative decoding when memory exceeds 5.5GB
    if (current_memory_bytes > MEMORY_PRESSURE_THRESHOLD) {
        if (speculative_decoder_->is_enabled()) {
            std::cout << "[LLMService] Memory pressure detected (" 
                      << (current_memory_bytes / (1024.0 * 1024 * 1024)) 
                      << " GB), disabling speculative decoding" << std::endl;
            speculative_decoder_->set_enabled(false);
        }
    } else {
        // Re-enable if memory drops below threshold
        if (!speculative_decoder_->is_enabled()) {
            std::cout << "[LLMService] Memory pressure relieved (" 
                      << (current_memory_bytes / (1024.0 * 1024 * 1024)) 
                      << " GB), enabling speculative decoding" << std::endl;
            speculative_decoder_->set_enabled(true);
        }
    }
}

uint64_t LLMServiceImpl::get_memory_usage() const {
    return current_memory_usage_;
}

}  // namespace edgemind
