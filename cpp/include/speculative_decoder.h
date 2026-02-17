#pragma once

#include <vector>
#include <memory>
#include <cstdint>

// Forward declarations for llama.cpp types
struct llama_model;
struct llama_context;
struct llama_token;

namespace edgemind {

// Forward declaration
struct LoadedModel;

// Speculative decoder for accelerated token generation
// Implements Requirements 2.1, 2.2, 2.3, 2.5
class SpeculativeDecoder {
public:
    SpeculativeDecoder();
    ~SpeculativeDecoder() = default;
    
    // Set the draft model for speculation (Llama-160M)
    // Must be called before using prediction methods
    void set_draft_model(LoadedModel* draft_model);
    
    // Set the target model for verification (Llama-3-8B)
    // Must be called before using verification methods
    void set_target_model(LoadedModel* target_model);
    
    // Enable or disable speculative decoding
    // Automatically disabled when memory pressure exceeds threshold (Requirement 2.5)
    void set_enabled(bool enabled);
    
    // Check if speculative decoding is currently enabled
    bool is_enabled() const { return enabled_; }
    
    // Predict K candidate tokens using draft model (Requirement 2.1)
    // Returns empty vector if draft model is not set or disabled
    std::vector<int> predict_candidates(
        const std::vector<int>& context_tokens,
        int k = 4
    );
    
    // Verify predictions in parallel and return accepted tokens (Requirement 2.2, 2.3)
    // Uses batch verification for efficiency
    // Returns only tokens that match the target model's predictions
    std::vector<int> verify_and_accept(
        const std::vector<int>& context_tokens,
        const std::vector<int>& candidate_tokens
    );
    
    // Full speculative decoding step combining prediction and verification
    // Returns accepted tokens (may be empty if all rejected)
    std::vector<int> speculative_decode_step(
        const std::vector<int>& context_tokens,
        int k = 4
    );
    
    // Get acceptance rate statistics (for telemetry)
    float get_acceptance_rate() const;
    
    // Get total number of predictions made
    int get_total_predictions() const { return total_predictions_; }
    
    // Get number of accepted predictions
    int get_accepted_predictions() const { return accepted_predictions_; }
    
    // Reset statistics
    void reset_stats();
    
private:
    // Sample a token from logits using greedy sampling
    int sample_token(const std::vector<float>& logits) const;
    
    // Run draft model inference to get next token logits
    std::vector<float> run_draft_inference(const std::vector<int>& tokens);
    
    // Run target model inference in batch mode for verification
    std::vector<std::vector<float>> run_target_inference_batch(
        const std::vector<int>& context,
        const std::vector<int>& candidates
    );
    
    LoadedModel* draft_model_;
    LoadedModel* target_model_;
    bool enabled_;
    
    // Statistics for telemetry (Requirement 8.5)
    int total_predictions_;
    int accepted_predictions_;
};

}  // namespace edgemind
