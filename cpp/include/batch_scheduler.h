#pragma once

#include <array>
#include <mutex>
#include <optional>
#include <vector>
#include <queue>
#include <functional>
#include "paged_attention.h"

namespace edgemind {

// Slot for continuous batching
struct Slot {
    int id;
    bool active;
    std::vector<int> token_ids;
    std::vector<Page*> kv_pages;
    int num_tokens_generated;
    int max_tokens;
    float* logits_buffer;
    
    Slot() : id(-1), active(false), num_tokens_generated(0), 
             max_tokens(0), logits_buffer(nullptr) {}
};

// Queued request waiting for a slot
struct QueuedRequest {
    int request_id;
    std::function<void(int)> callback;  // Called with allocated slot_id
    
    QueuedRequest(int id, std::function<void(int)> cb) 
        : request_id(id), callback(std::move(cb)) {}
};

// Batch scheduler for continuous batching with slot-based scheduling
class BatchScheduler {
public:
    static constexpr int MAX_SLOTS = 4;
    
    BatchScheduler();
    ~BatchScheduler();
    
    // Allocate a slot for a new query
    // Returns slot_id if available, nullopt if all slots are full
    std::optional<int> allocate_slot();
    
    // Free a slot when query completes
    // Automatically assigns slot to next queued request if any
    void free_slot(int slot_id);
    
    // Get list of active slot IDs
    std::vector<int> get_active_slots() const;
    
    // Check if any slot is available
    bool has_available_slot() const;
    
    // Get slot by ID
    Slot* get_slot(int slot_id);
    
    // Queue a request when slots are full (FIFO ordering)
    // Returns request_id for tracking
    int enqueue_request(std::function<void(int)> callback);
    
    // Get number of queued requests
    size_t get_queue_size() const;
    
    // Check if queue is empty
    bool is_queue_empty() const;
    
private:
    std::array<Slot, MAX_SLOTS> slots_;
    std::queue<QueuedRequest> request_queue_;
    int next_request_id_;
    mutable std::mutex mutex_;
    
    // Process next queued request if available (must be called with lock held)
    void process_next_queued_request();
};

}  // namespace edgemind
