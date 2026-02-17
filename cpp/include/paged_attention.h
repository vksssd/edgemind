#pragma once

#include <cstddef>
#include <cstdint>
#include <memory>
#include <mutex>
#include <queue>
#include <vector>

namespace edgemind {

// Fixed-size page for attention KV cache
struct Page {
    void* data;
    size_t size;
    uint64_t last_access_time;
    int slot_id;
    
    Page() : data(nullptr), size(0), last_access_time(0), slot_id(-1) {}
};

// Memory statistics
struct MemoryStats {
    size_t total_pages;
    size_t allocated_pages;
    size_t free_pages;
    size_t total_bytes;
    size_t allocated_bytes;
};

// Paged attention manager for memory-efficient KV cache
class PagedAttentionManager {
public:
    static constexpr size_t PAGE_SIZE = 256 * 1024;  // 256KB per page
    
    explicit PagedAttentionManager(size_t total_memory_bytes);
    ~PagedAttentionManager();
    
    // Allocate pages for a new sequence
    std::vector<Page*> allocate_pages(int num_pages);
    
    // Free pages when sequence completes
    void free_pages(const std::vector<Page*>& pages);
    
    // Evict least-recently-used pages
    int evict_lru_pages(int num_pages);
    
    // Get memory statistics
    MemoryStats get_stats() const;
    
private:
    struct LRUComparator {
        bool operator()(const Page* a, const Page* b) const {
            return a->last_access_time > b->last_access_time;
        }
    };
    
    std::vector<std::unique_ptr<Page>> page_pool_;
    std::priority_queue<Page*, std::vector<Page*>, LRUComparator> lru_queue_;
    mutable std::mutex mutex_;
    size_t total_pages_;
    size_t allocated_pages_;
};

}  // namespace edgemind
