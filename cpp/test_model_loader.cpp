#include "model_loader.h"
#include <iostream>
#include <fstream>
#include <cassert>
#include <cstdio>

using namespace edgemind;

// Helper function to create a test file
std::string create_test_file(const std::string& content) {
    std::string filename = "/tmp/test_model_" + std::to_string(rand()) + ".bin";
    std::ofstream file(filename, std::ios::binary);
    file << content;
    file.close();
    return filename;
}

void test_checksum_computation() {
    std::cout << "Test: Checksum computation" << std::endl;
    
    ModelLoader loader;
    
    // Create a test file with known content
    std::string test_content = "Hello, EdgeMind!";
    std::string test_file = create_test_file(test_content);
    
    // Compute checksum
    std::string checksum = loader.compute_checksum(test_file);
    
    std::cout << "  Test file: " << test_file << std::endl;
    std::cout << "  Content: " << test_content << std::endl;
    std::cout << "  Checksum: " << checksum << std::endl;
    
    // Verify checksum is not empty and has correct length (64 hex chars for SHA256)
    assert(!checksum.empty());
    assert(checksum.length() == 64);
    
    // Compute again to verify consistency
    std::string checksum2 = loader.compute_checksum(test_file);
    assert(checksum == checksum2);
    
    // Clean up
    std::remove(test_file.c_str());
    
    std::cout << "  ✓ Checksum computation works correctly" << std::endl;
}

void test_checksum_verification() {
    std::cout << "\nTest: Checksum verification" << std::endl;
    
    ModelLoader loader;
    
    // Create a test file
    std::string test_content = "Test model data";
    std::string test_file = create_test_file(test_content);
    
    // Compute the correct checksum
    std::string correct_checksum = loader.compute_checksum(test_file);
    std::cout << "  Correct checksum: " << correct_checksum << std::endl;
    
    // Test with correct checksum
    bool result = loader.verify_checksum(test_file, correct_checksum);
    assert(result == true);
    std::cout << "  ✓ Correct checksum verified" << std::endl;
    
    // Test with incorrect checksum
    std::string wrong_checksum = "0000000000000000000000000000000000000000000000000000000000000000";
    result = loader.verify_checksum(test_file, wrong_checksum);
    assert(result == false);
    std::cout << "  ✓ Incorrect checksum rejected" << std::endl;
    
    // Test with empty checksum (should skip verification)
    result = loader.verify_checksum(test_file, "");
    assert(result == true);
    std::cout << "  ✓ Empty checksum skips verification" << std::endl;
    
    // Clean up
    std::remove(test_file.c_str());
}

void test_model_config() {
    std::cout << "\nTest: Model configuration" << std::endl;
    
    // Test Q4_0 configuration (Llama-3-8B)
    ModelConfig llm_config;
    llm_config.model_path = "/opt/edgemind/models/llama-3-8b-q4.gguf";
    llm_config.quantization = QuantizationType::Q4_0;
    llm_config.checksum = "";
    llm_config.use_mmap = true;
    llm_config.context_length = 4096;
    llm_config.batch_size = 512;
    
    assert(llm_config.quantization == QuantizationType::Q4_0);
    assert(llm_config.use_mmap == true);
    assert(llm_config.context_length == 4096);
    std::cout << "  ✓ Q4_0 configuration created" << std::endl;
    
    // Test Q8_0 configuration (Llama-160M)
    ModelConfig draft_config;
    draft_config.model_path = "/opt/edgemind/models/llama-160m-q8.gguf";
    draft_config.quantization = QuantizationType::Q8_0;
    draft_config.checksum = "";
    draft_config.use_mmap = true;
    draft_config.context_length = 4096;
    draft_config.batch_size = 512;
    
    assert(draft_config.quantization == QuantizationType::Q8_0);
    assert(draft_config.use_mmap == true);
    std::cout << "  ✓ Q8_0 configuration created" << std::endl;
}

void test_checksum_mismatch_handling() {
    std::cout << "\nTest: Checksum mismatch handling" << std::endl;
    
    ModelLoader loader;
    
    // Create a test file
    std::string test_content = "Model file content";
    std::string test_file = create_test_file(test_content);
    
    // Try to load with wrong checksum (should fail)
    ModelConfig config;
    config.model_path = test_file;
    config.quantization = QuantizationType::Q4_0;
    config.checksum = "0000000000000000000000000000000000000000000000000000000000000000";
    config.use_mmap = true;
    config.context_length = 4096;
    config.batch_size = 512;
    
    auto result = loader.load_model(config);
    
    // Should fail due to checksum mismatch
    assert(!result.has_value());
    std::cout << "  ✓ Model loading correctly fails on checksum mismatch" << std::endl;
    
    // Clean up
    std::remove(test_file.c_str());
}

int main() {
    std::cout << "==================================" << std::endl;
    std::cout << "Model Loader Unit Tests" << std::endl;
    std::cout << "==================================" << std::endl;
    std::cout << std::endl;
    
    try {
        test_checksum_computation();
        test_checksum_verification();
        test_model_config();
        test_checksum_mismatch_handling();
        
        std::cout << "\n==================================" << std::endl;
        std::cout << "All tests passed! ✓" << std::endl;
        std::cout << "==================================" << std::endl;
        
        return 0;
    } catch (const std::exception& e) {
        std::cerr << "\n✗ Test failed with exception: " << e.what() << std::endl;
        return 1;
    }
}
