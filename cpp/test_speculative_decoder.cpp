#include "speculative_decoder.h"
#include "model_loader.h"
#include <iostream>
#include <cassert>
#include <vector>

using namespace edgemind;

void test_basic_prediction() {
    std::cout << "\n=== Test: Basic Prediction ===" << std::endl;
    
    SpeculativeDecoder decoder;
    
    // Test without models (should return empty)
    std::vector<int> context = {1, 2, 3, 4, 5};
    auto candidates = decoder.predict_candidates(context, 4);
    
    assert(candidates.empty());
    std::cout << "✓ Prediction without models returns empty" << std::endl;
}

void test_enable_disable() {
    std::cout << "\n=== Test: Enable/Disable ===" << std::endl;
    
    SpeculativeDecoder decoder;
    
    // Initially enabled
    assert(decoder.is_enabled());
    std::cout << "✓ Initially enabled" << std::endl;
    
    // Disable
    decoder.set_enabled(false);
    assert(!decoder.is_enabled());
    std::cout << "✓ Can be disabled" << std::endl;
    
    // Re-enable
    decoder.set_enabled(true);
    assert(decoder.is_enabled());
    std::cout << "✓ Can be re-enabled" << std::endl;
}

void test_statistics() {
    std::cout << "\n=== Test: Statistics ===" << std::endl;
    
    SpeculativeDecoder decoder;
    
    // Initial stats
    assert(decoder.get_total_predictions() == 0);
    assert(decoder.get_accepted_predictions() == 0);
    assert(decoder.get_acceptance_rate() == 0.0f);
    std::cout << "✓ Initial statistics are zero" << std::endl;
    
    // Reset stats
    decoder.reset_stats();
    assert(decoder.get_total_predictions() == 0);
    std::cout << "✓ Statistics can be reset" << std::endl;
}

void test_disabled_prediction() {
    std::cout << "\n=== Test: Disabled Prediction ===" << std::endl;
    
    SpeculativeDecoder decoder;
    decoder.set_enabled(false);
    
    std::vector<int> context = {1, 2, 3};
    auto candidates = decoder.predict_candidates(context, 4);
    
    assert(candidates.empty());
    std::cout << "✓ Disabled decoder returns empty predictions" << std::endl;
}

void test_speculative_decode_step() {
    std::cout << "\n=== Test: Speculative Decode Step ===" << std::endl;
    
    SpeculativeDecoder decoder;
    
    std::vector<int> context = {1, 2, 3, 4, 5};
    
    // Without models, should return empty
    auto result = decoder.speculative_decode_step(context, 4);
    assert(result.empty());
    std::cout << "✓ Speculative decode step without models returns empty" << std::endl;
    
    // When disabled, should also return empty (or fallback)
    decoder.set_enabled(false);
    result = decoder.speculative_decode_step(context, 4);
    // Result may be empty or contain fallback token
    std::cout << "✓ Speculative decode step when disabled handled" << std::endl;
}

void test_memory_pressure_scenario() {
    std::cout << "\n=== Test: Memory Pressure Scenario ===" << std::endl;
    
    SpeculativeDecoder decoder;
    
    // Simulate normal operation
    assert(decoder.is_enabled());
    std::cout << "✓ Decoder starts enabled" << std::endl;
    
    // Simulate memory pressure (would be called by LLMService)
    decoder.set_enabled(false);
    assert(!decoder.is_enabled());
    std::cout << "✓ Decoder can be disabled under memory pressure" << std::endl;
    
    // Simulate memory pressure relief
    decoder.set_enabled(true);
    assert(decoder.is_enabled());
    std::cout << "✓ Decoder can be re-enabled when memory pressure relieved" << std::endl;
}

void test_acceptance_rate_calculation() {
    std::cout << "\n=== Test: Acceptance Rate Calculation ===" << std::endl;
    
    SpeculativeDecoder decoder;
    
    // With no predictions, rate should be 0
    assert(decoder.get_acceptance_rate() == 0.0f);
    std::cout << "✓ Acceptance rate is 0 with no predictions" << std::endl;
    
    // Note: In real usage, the acceptance rate would be updated
    // by verify_and_accept() method during actual inference
}

int main() {
    std::cout << "==================================" << std::endl;
    std::cout << "Speculative Decoder Tests" << std::endl;
    std::cout << "==================================" << std::endl;
    
    try {
        test_basic_prediction();
        test_enable_disable();
        test_statistics();
        test_disabled_prediction();
        test_speculative_decode_step();
        test_memory_pressure_scenario();
        test_acceptance_rate_calculation();
        
        std::cout << "\n==================================" << std::endl;
        std::cout << "All tests passed! ✓" << std::endl;
        std::cout << "==================================" << std::endl;
        
        return 0;
    } catch (const std::exception& e) {
        std::cerr << "\n✗ Test failed with exception: " << e.what() << std::endl;
        return 1;
    }
}
