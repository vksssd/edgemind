#include "paged_attention.h"
#include <iostream>
#include <chrono>
#include <thread>
#include <cassert>

using namespace edgemind;

void test_page_allocation() {
    std::cout << "Testing page allocation..." << std::endl;
    
    // Create manager with 10MB (40 pages of 256KB each)
    PagedAttentionManager manager(10 * 1024 * 1024);
    
    auto stats = manager.get_stats();
    assert(stats.total_pages == 40);
    assert(stats.allocated_pages == 0);
    assert(stats.free_pages == 40);
    
    // Allocate 10 pages
    auto pages = manager.allocate_pages(10);
    assert(pages.size() == 10);
    
    // Verify all pages have correct size
    for (auto* page : pages) {
        assert(page->size == PagedAttentionManager::PAGE_SIZE);
        assert(page->data != nullptr);
        assert(page->slot_id != -1);  // Should be marked as allocated
    }
    
    stats = manager.get_stats();
    assert(stats.allocated_pages == 10);
    assert(stats.free_pages == 30);
    
    std::cout << "✓ Page allocation test passed" << std::endl;
}

void test_page_deallocation() {
    std::cout << "Testing page deallocation..." << std::endl;
    
    PagedAttentionManager manager(10 * 1024 * 1024);
    
    // Allocate pages
    auto pages = manager.allocate_pages(10);
    
    // Measure deallocation time
    auto start = std::chrono::high_resolution_clock::now();
    manager.free_pages(pages);
    auto end = std::chrono::high_resolution_clock::now();
    
    auto duration_ms = std::chrono::duration_cast<std::chrono::milliseconds>(end - start).count();
    
    std::cout << "  Deallocation time: " << duration_ms << "ms" << std::endl;
    assert(duration_ms < 10);  // Should be under 10ms (Requirement 6.5)
    
    auto stats = manager.get_stats();
    assert(stats.allocated_pages == 0);
    assert(stats.free_pages == 40);
    
    std::cout << "✓ Page deallocation test passed" << std::endl;
}

void test_lru_eviction() {
    std::cout << "Testing LRU eviction..." << std::endl;
    
    PagedAttentionManager manager(10 * 1024 * 1024);
    
    // Allocate all pages
    auto pages1 = manager.allocate_pages(20);
    std::this_thread::sleep_for(std::chrono::milliseconds(10));
    auto pages2 = manager.allocate_pages(20);
    
    auto stats = manager.get_stats();
    assert(stats.allocated_pages == 40);
    assert(stats.free_pages == 0);
    
    // Evict 10 oldest pages (should be from pages1)
    int evicted = manager.evict_lru_pages(10);
    assert(evicted == 10);
    
    stats = manager.get_stats();
    assert(stats.allocated_pages == 30);
    assert(stats.free_pages == 10);
    
    // Verify we can allocate again
    auto pages3 = manager.allocate_pages(10);
    assert(pages3.size() == 10);
    
    std::cout << "✓ LRU eviction test passed" << std::endl;
}

void test_insufficient_pages() {
    std::cout << "Testing insufficient pages error..." << std::endl;
    
    PagedAttentionManager manager(1 * 1024 * 1024);  // Only 4 pages
    
    auto stats = manager.get_stats();
    std::cout << "  Total pages: " << stats.total_pages << std::endl;
    
    try {
        // Try to allocate more pages than available
        auto pages = manager.allocate_pages(stats.total_pages + 1);
        assert(false);  // Should not reach here
    } catch (const std::runtime_error& e) {
        std::cout << "  Expected error: " << e.what() << std::endl;
    }
    
    // Verify no pages were allocated
    stats = manager.get_stats();
    assert(stats.allocated_pages == 0);
    
    std::cout << "✓ Insufficient pages test passed" << std::endl;
}

void test_page_size() {
    std::cout << "Testing page size is 256KB..." << std::endl;
    
    assert(PagedAttentionManager::PAGE_SIZE == 256 * 1024);
    
    PagedAttentionManager manager(10 * 1024 * 1024);
    auto pages = manager.allocate_pages(5);
    
    for (auto* page : pages) {
        assert(page->size == 256 * 1024);  // Requirement 6.4
    }
    
    std::cout << "✓ Page size test passed" << std::endl;
}

int main() {
    std::cout << "Running PagedAttentionManager tests..." << std::endl;
    std::cout << std::endl;
    
    try {
        test_page_size();
        test_page_allocation();
        test_page_deallocation();
        test_lru_eviction();
        test_insufficient_pages();
        
        std::cout << std::endl;
        std::cout << "All tests passed! ✓" << std::endl;
        return 0;
    } catch (const std::exception& e) {
        std::cerr << "Test failed: " << e.what() << std::endl;
        return 1;
    }
}
