#include "paged_attention.h"
#include <chrono>
#include <cstdlib>
#include <stdexcept>

namespace edgemind {

PagedAttentionManager::PagedAttentionManager(size_t total_memory_bytes)
    : total_pages_(total_memory_bytes / PAGE_SIZE), allocated_pages_(0) {
    
    // Pre-allocate all pages
    page_pool_.reserve(total_pages_);
    for (size_t i = 0; i < total_pages_; ++i) {
        auto page = std::make_unique<Page>();
        page->data = std::aligned_alloc(64, PAGE_SIZE);  // 64-byte alignment
        if (!page->data) {
            throw std::runtime_error("Failed to allocate page memory");
        }
        page->size = PAGE_SIZE;
        page->last_access_time = 0;
        page->slot_id = -1;
        page_pool_.push_back(std::move(page));
    }
}

PagedAttentionManager::~PagedAttentionManager() {
    for (auto& page : page_pool_) {
        if (page->data) {
            std::free(page->data);
        }
    }
}

std::vector<Page*> PagedAttentionManager::allocate_pages(int num_pages) {
    std::lock_guard<std::mutex> lock(mutex_);
    
    if (num_pages <= 0) {
        throw std::invalid_argument("num_pages must be positive");
    }
    
    std::vector<Page*> allocated;
    allocated.reserve(num_pages);
    
    auto now = std::chrono::steady_clock::now().time_since_epoch().count();
    
    // Find free pages (slot_id == -1 indicates free)
    for (auto& page : page_pool_) {
        if (page->slot_id == -1) {  // Page is free
            page->last_access_time = now;
            page->slot_id = 0;  // Mark as allocated (actual slot_id set by caller)
            allocated.push_back(page.get());
            
            if (static_cast<int>(allocated.size()) >= num_pages) {
                break;
            }
        }
    }
    
    if (static_cast<int>(allocated.size()) < num_pages) {
        // Rollback partial allocation to maintain consistency
        for (auto* page : allocated) {
            page->slot_id = -1;
            page->last_access_time = 0;
        }
        throw std::runtime_error("Insufficient free pages");
    }
    
    allocated_pages_ += allocated.size();
    return allocated;
}

void PagedAttentionManager::free_pages(const std::vector<Page*>& pages) {
    std::lock_guard<std::mutex> lock(mutex_);
    
    // Return pages to pool by marking as free (Requirement 6.5: within 10ms)
    for (auto* page : pages) {
        page->slot_id = -1;
        page->last_access_time = 0;
    }
    
    allocated_pages_ -= pages.size();
}

int PagedAttentionManager::evict_lru_pages(int num_pages) {
    std::lock_guard<std::mutex> lock(mutex_);
    
    // Build LRU priority queue from allocated pages
    // Pages with oldest last_access_time are evicted first
    std::priority_queue<Page*, std::vector<Page*>, LRUComparator> lru;
    for (auto& page : page_pool_) {
        if (page->slot_id != -1) {  // Only consider allocated pages
            lru.push(page.get());
        }
    }
    
    int evicted = 0;
    while (!lru.empty() && evicted < num_pages) {
        auto* page = lru.top();
        lru.pop();
        
        // Free the page
        page->slot_id = -1;
        page->last_access_time = 0;
        evicted++;
    }
    
    allocated_pages_ -= evicted;
    return evicted;
}

MemoryStats PagedAttentionManager::get_stats() const {
    std::lock_guard<std::mutex> lock(mutex_);
    
    return MemoryStats{
        .total_pages = total_pages_,
        .allocated_pages = allocated_pages_,
        .free_pages = total_pages_ - allocated_pages_,
        .total_bytes = total_pages_ * PAGE_SIZE,
        .allocated_bytes = allocated_pages_ * PAGE_SIZE
    };
}

}  // namespace edgemind
