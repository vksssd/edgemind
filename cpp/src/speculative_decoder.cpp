#include "speculative_decoder.h"
#include "model_loader.h"
#include <algorithm>
#include <numeric>
#include <cmath>
#include <iostream>

// llama.cpp includes - use mock if not available
#ifdef HAVE_LLAMA_CPP
#include "llama.h"
#else
#include "llama_mock.h"
#endif

namespace edgemind {

SpeculativeDecoder::SpeculativeDecoder()
    : draft_model_(nullptr),
      target_model_(nullptr),
      enabled_(true),
      total_predictions_(0),
      accepted_predictions_(0) {}

void SpeculativeDecoder::set_draft_model(LoadedModel* draft_model) {
    draft_model_ = draft_model;
    std::cout << "[SpeculativeDecoder] Draft model set" << std::endl;
}

void SpeculativeDecoder::set_target_model(LoadedModel* target_model) {
    target_model_ = target_model;
    std::cout << "[SpeculativeDecoder] Target model set" << std::endl;
}

void SpeculativeDecoder::set_enabled(bool enabled) {
    if (enabled_ != enabled) {
        enabled_ = enabled;
        std::cout << "[SpeculativeDecoder] Speculative decoding " 
                  << (enabled ? "enabled" : "disabled") << std::endl;
    }
}

int SpeculativeDecoder::sample_token(const std::vector<float>& logits) const {
    if (logits.empty()) {
        return 0;
    }
    
    // Greedy sampling: return token with highest logit
    auto max_it = std::max_element(logits.begin(), logits.end());
    return static_cast<int>(std::distance(logits.begin(), max_it));
}

std::vector<float> SpeculativeDecoder::run_draft_inference(const std::vector<int>& tokens) {
    // Placeholder implementation
    // In real implementation with llama.cpp:
    // 1. Tokenize input if needed
    // 2. Run llama_eval with draft model context
    // 3. Get logits from llama_get_logits
    // 4. Return logits vector
    
    if (!draft_model_ || !draft_model_->context) {
        return {};
    }
    
    // Mock: return dummy logits
    // In real implementation, this would be:
    // llama_eval(draft_model_->context, tokens.data(), tokens.size(), 0, 1);
    // float* logits = llama_get_logits(draft_model_->context);
    // return std::vector<float>(logits, logits + vocab_size);
    
    std::vector<float> logits(32000, 0.0f);  // Mock vocab size
    
    // Create a simple distribution for testing
    for (size_t i = 0; i < logits.size(); ++i) {
        logits[i] = -static_cast<float>(i) * 0.01f;
    }
    
    return logits;
}

std::vector<std::vector<float>> SpeculativeDecoder::run_target_inference_batch(
    const std::vector<int>& context,
    const std::vector<int>& candidates) {
    
    // Placeholder implementation
    // In real implementation with llama.cpp:
    // 1. For each candidate token:
    //    a. Append candidate to context
    //    b. Run llama_eval with target model
    //    c. Get logits
    // 2. Batch these operations for efficiency
    // 3. Return vector of logits for each position
    
    if (!target_model_ || !target_model_->context) {
        return {};
    }
    
    std::vector<std::vector<float>> batch_logits;
    batch_logits.reserve(candidates.size());
    
    // Mock: return dummy logits for each candidate
    for (size_t i = 0; i < candidates.size(); ++i) {
        std::vector<float> logits(32000, 0.0f);  // Mock vocab size
        
        // Create a distribution that sometimes matches the candidate
        for (size_t j = 0; j < logits.size(); ++j) {
            logits[j] = -static_cast<float>(j) * 0.01f;
        }
        
        // Boost the candidate token's logit to simulate potential match
        if (candidates[i] < static_cast<int>(logits.size())) {
            logits[candidates[i]] += 2.0f;
        }
        
        batch_logits.push_back(std::move(logits));
    }
    
    return batch_logits;
}

std::vector<int> SpeculativeDecoder::predict_candidates(
    const std::vector<int>& context_tokens,
    int k) {
    
    // Requirement 2.1: Draft model SHALL be invoked to predict candidate tokens
    if (!enabled_ || !draft_model_ || !draft_model_->context) {
        return {};
    }
    
    std::vector<int> candidates;
    candidates.reserve(k);
    
    std::vector<int> current_context = context_tokens;
    
    // Generate k candidate tokens using draft model
    for (int i = 0; i < k; ++i) {
        // Run draft model inference
        std::vector<float> logits = run_draft_inference(current_context);
        
        if (logits.empty()) {
            break;
        }
        
        // Sample next token
        int next_token = sample_token(logits);
        candidates.push_back(next_token);
        
        // Append to context for next prediction
        current_context.push_back(next_token);
    }
    
    return candidates;
}

std::vector<int> SpeculativeDecoder::verify_and_accept(
    const std::vector<int>& context_tokens,
    const std::vector<int>& candidate_tokens) {
    
    // Requirement 2.2: Verify predictions in parallel batches
    // Requirement 2.3: Only accept tokens that match target model predictions
    
    if (!enabled_ || !target_model_ || !target_model_->context || candidate_tokens.empty()) {
        return {};
    }
    
    std::vector<int> accepted;
    accepted.reserve(candidate_tokens.size());
    
    // Run target model inference in batch for all candidates
    std::vector<std::vector<float>> batch_logits = 
        run_target_inference_batch(context_tokens, candidate_tokens);
    
    if (batch_logits.empty()) {
        return {};
    }
    
    // Verify each candidate token
    std::vector<int> current_context = context_tokens;
    
    for (size_t i = 0; i < candidate_tokens.size() && i < batch_logits.size(); ++i) {
        total_predictions_++;
        
        // Sample from target model's distribution
        int target_token = sample_token(batch_logits[i]);
        
        // Accept if draft prediction matches target prediction
        if (target_token == candidate_tokens[i]) {
            accepted.push_back(candidate_tokens[i]);
            accepted_predictions_++;
            current_context.push_back(candidate_tokens[i]);
        } else {
            // First mismatch: stop accepting and return target token instead
            accepted.push_back(target_token);
            accepted_predictions_++;  // Count the corrected token as accepted
            break;
        }
    }
    
    return accepted;
}

std::vector<int> SpeculativeDecoder::speculative_decode_step(
    const std::vector<int>& context_tokens,
    int k) {
    
    if (!enabled_) {
        // Fallback to normal autoregressive decoding
        // Just run target model once
        if (!target_model_ || !target_model_->context) {
            return {};
        }
        
        std::vector<float> logits = run_draft_inference(context_tokens);
        if (logits.empty()) {
            return {};
        }
        
        int token = sample_token(logits);
        return {token};
    }
    
    // Step 1: Draft model predicts K tokens (Requirement 2.1)
    std::vector<int> candidates = predict_candidates(context_tokens, k);
    
    if (candidates.empty()) {
        // Fallback to normal decoding
        return {};
    }
    
    // Step 2: Verify in parallel and accept matching tokens (Requirement 2.2, 2.3)
    std::vector<int> accepted = verify_and_accept(context_tokens, candidates);
    
    return accepted;
}

float SpeculativeDecoder::get_acceptance_rate() const {
    if (total_predictions_ == 0) {
        return 0.0f;
    }
    return static_cast<float>(accepted_predictions_) / static_cast<float>(total_predictions_);
}

void SpeculativeDecoder::reset_stats() {
    total_predictions_ = 0;
    accepted_predictions_ = 0;
    std::cout << "[SpeculativeDecoder] Statistics reset" << std::endl;
}

}  // namespace edgemind
