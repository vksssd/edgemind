#include <iostream>
#include <string>
#include <vector>
#include <cstring>
#include "llama.h"

// Simple chatbot with real LLM inference using llama.cpp
class SimpleLLMChatbot {
public:
    SimpleLLMChatbot(const std::string& model_path) {
        std::cout << "Initializing EdgeMind Chatbot with real LLM..." << std::endl;
        
        // Load dynamic backends
        ggml_backend_load_all();
        
        // Load model
        std::cout << "Loading model from: " << model_path << std::endl;
        
        llama_model_params model_params = llama_model_default_params();
        model_params.n_gpu_layers = 0;  // CPU only for now (change to 99 for GPU)
        
        model_ = llama_model_load_from_file(model_path.c_str(), model_params);
        if (!model_) {
            throw std::runtime_error("Failed to load model from " + model_path);
        }
        
        vocab_ = llama_model_get_vocab(model_);
        
        std::cout << "✓ Model loaded successfully" << std::endl;
        
        // Create context
        llama_context_params ctx_params = llama_context_default_params();
        ctx_params.n_ctx = 2048;  // Context size
        ctx_params.n_batch = 512;  // Batch size
        ctx_params.no_perf = false;  // Enable performance counters
        
        ctx_ = llama_init_from_model(model_, ctx_params);
        if (!ctx_) {
            llama_model_free(model_);
            throw std::runtime_error("Failed to create context");
        }
        
        std::cout << "✓ Context created" << std::endl;
        std::cout << "✓ Context size: " << ctx_params.n_ctx << " tokens" << std::endl;
        std::cout << "✓ Batch size: " << ctx_params.n_batch << std::endl;
        
        // Initialize sampler
        auto sparams = llama_sampler_chain_default_params();
        sparams.no_perf = false;
        sampler_ = llama_sampler_chain_init(sparams);
        
        // Add temperature sampling
        llama_sampler_chain_add(sampler_, llama_sampler_init_temp(0.8f));
        // Add top-k sampling
        llama_sampler_chain_add(sampler_, llama_sampler_init_top_k(40));
        // Add top-p sampling
        llama_sampler_chain_add(sampler_, llama_sampler_init_top_p(0.95f, 1));
        // Add dist sampler for final token selection
        llama_sampler_chain_add(sampler_, llama_sampler_init_dist(1234));
        
        std::cout << "✓ Sampler initialized" << std::endl;
    }
    
    ~SimpleLLMChatbot() {
        if (sampler_) {
            llama_sampler_free(sampler_);
        }
        if (ctx_) {
            llama_free(ctx_);
        }
        if (model_) {
            llama_model_free(model_);
        }
        // Note: ggml_backend_unload_all() doesn't exist, backends are cleaned up automatically
    }
    
    std::string generate_response(const std::string& user_input, int max_tokens = 100) {
        std::cout << "[LLM] Processing query..." << std::endl;
        
        // Build prompt
        std::string prompt = "User: " + user_input + "\nAssistant:";
        
        // Tokenize prompt
        const int n_prompt = -llama_tokenize(vocab_, prompt.c_str(), prompt.size(), NULL, 0, true, true);
        
        std::vector<llama_token> prompt_tokens(n_prompt);
        if (llama_tokenize(vocab_, prompt.c_str(), prompt.size(), prompt_tokens.data(), prompt_tokens.size(), true, true) < 0) {
            return "[ERROR] Failed to tokenize prompt";
        }
        
        std::cout << "[LLM] Prompt tokenized: " << n_prompt << " tokens" << std::endl;
        
        // Prepare batch for prefill
        llama_batch batch = llama_batch_get_one(prompt_tokens.data(), prompt_tokens.size());
        
        // Decode (prefill)
        if (llama_decode(ctx_, batch) != 0) {
            return "[ERROR] Failed to decode prompt";
        }
        
        std::cout << "[LLM] Generating response..." << std::endl;
        
        // Generate tokens
        std::string response;
        int n_generated = 0;
        
        while (n_generated < max_tokens) {
            // Sample next token
            llama_token new_token = llama_sampler_sample(sampler_, ctx_, -1);
            
            // Check for EOS
            if (llama_vocab_is_eog(vocab_, new_token)) {
                break;
            }
            
            // Accept the token
            llama_sampler_accept(sampler_, new_token);
            
            // Decode token to text
            char buf[128];
            int n = llama_token_to_piece(vocab_, new_token, buf, sizeof(buf), 0, true);
            if (n < 0) {
                break;
            }
            
            response.append(buf, n);
            
            // Prepare next batch
            batch = llama_batch_get_one(&new_token, 1);
            
            // Decode
            if (llama_decode(ctx_, batch) != 0) {
                break;
            }
            
            n_generated++;
            
            // Print progress
            if (n_generated % 10 == 0) {
                std::cout << "." << std::flush;
            }
        }
        
        std::cout << std::endl;
        std::cout << "[LLM] Generated " << n_generated << " tokens" << std::endl;
        
        // Reset sampler for next generation
        llama_sampler_reset(sampler_);
        
        return response;
    }
    
    void print_stats() {
        std::cout << "\n=== System Stats ===" << std::endl;
        std::cout << "Model: " << (model_ ? "Loaded" : "Not loaded") << std::endl;
        std::cout << "Context: " << (ctx_ ? "Active" : "Inactive") << std::endl;
        std::cout << "Vocab size: " << llama_vocab_n_tokens(vocab_) << std::endl;
        std::cout << "===================\n" << std::endl;
    }
    
private:
    llama_model* model_ = nullptr;
    llama_context* ctx_ = nullptr;
    const llama_vocab* vocab_ = nullptr;
    llama_sampler* sampler_ = nullptr;
};

int main(int argc, char** argv) {
    std::cout << "╔════════════════════════════════════════╗" << std::endl;
    std::cout << "║   EdgeMind Embedded AI Assistant      ║" << std::endl;
    std::cout << "║   Real LLM Chatbot                    ║" << std::endl;
    std::cout << "╚════════════════════════════════════════╝" << std::endl;
    std::cout << std::endl;
    
    if (argc < 2) {
        std::cerr << "Usage: " << argv[0] << " <model_path>" << std::endl;
        std::cerr << "\nExample:" << std::endl;
        std::cerr << "  " << argv[0] << " models/tinyllama-1.1b-chat-v1.0.Q4_K_M.gguf" << std::endl;
        std::cerr << "\nDownload a model from:" << std::endl;
        std::cerr << "  https://huggingface.co/TheBloke/TinyLlama-1.1B-Chat-v1.0-GGUF" << std::endl;
        return 1;
    }
    
    try {
        SimpleLLMChatbot chatbot(argv[1]);
        
        std::cout << "\nChatbot ready! Type your messages (or 'quit' to exit, 'stats' for system info)\n" << std::endl;
        
        std::string input;
        while (true) {
            std::cout << "You: ";
            std::getline(std::cin, input);
            
            if (input.empty()) {
                continue;
            }
            
            if (input == "quit" || input == "exit") {
                std::cout << "\nGoodbye!" << std::endl;
                break;
            }
            
            if (input == "stats") {
                chatbot.print_stats();
                continue;
            }
            
            std::string response = chatbot.generate_response(input);
            std::cout << "Bot: " << response << std::endl;
            std::cout << std::endl;
        }
        
    } catch (const std::exception& e) {
        std::cerr << "Error: " << e.what() << std::endl;
        return 1;
    }
    
    return 0;
}
