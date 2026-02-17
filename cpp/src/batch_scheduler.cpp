#include "batch_scheduler.h"
#include <cstdlib>

namespace edgemind {

BatchScheduler::BatchScheduler() : next_request_id_(0) {
    for (int i = 0; i < MAX_SLOTS; ++i) {
        slots_[i].id = i;
        slots_[i].active = false;
        slots_[i].logits_buffer = static_cast<float*>(std::malloc(32000 * sizeof(float)));
    }
}

BatchScheduler::~BatchScheduler() {
    for (auto& slot : slots_) {
        if (slot.logits_buffer) {
            std::free(slot.logits_buffer);
        }
    }
}

std::optional<int> BatchScheduler::allocate_slot() {
    std::lock_guard<std::mutex> lock(mutex_);
    
    for (auto& slot : slots_) {
        if (!slot.active) {
            slot.active = true;
            slot.token_ids.clear();
            slot.kv_pages.clear();
            slot.num_tokens_generated = 0;
            slot.max_tokens = 0;
            return slot.id;
        }
    }
    
    return std::nullopt;  // No available slots
}

void BatchScheduler::free_slot(int slot_id) {
    std::lock_guard<std::mutex> lock(mutex_);
    
    if (slot_id >= 0 && slot_id < MAX_SLOTS) {
        slots_[slot_id].active = false;
        slots_[slot_id].token_ids.clear();
        slots_[slot_id].kv_pages.clear();
        
        // Process next queued request if any
        process_next_queued_request();
    }
}

std::vector<int> BatchScheduler::get_active_slots() const {
    std::lock_guard<std::mutex> lock(mutex_);
    
    std::vector<int> active;
    for (const auto& slot : slots_) {
        if (slot.active) {
            active.push_back(slot.id);
        }
    }
    return active;
}

bool BatchScheduler::has_available_slot() const {
    std::lock_guard<std::mutex> lock(mutex_);
    
    for (const auto& slot : slots_) {
        if (!slot.active) {
            return true;
        }
    }
    return false;
}

Slot* BatchScheduler::get_slot(int slot_id) {
    std::lock_guard<std::mutex> lock(mutex_);
    
    if (slot_id >= 0 && slot_id < MAX_SLOTS) {
        return &slots_[slot_id];
    }
    return nullptr;
}

int BatchScheduler::enqueue_request(std::function<void(int)> callback) {
    std::lock_guard<std::mutex> lock(mutex_);
    
    int request_id = next_request_id_++;
    request_queue_.emplace(request_id, std::move(callback));
    
    return request_id;
}

size_t BatchScheduler::get_queue_size() const {
    std::lock_guard<std::mutex> lock(mutex_);
    return request_queue_.size();
}

bool BatchScheduler::is_queue_empty() const {
    std::lock_guard<std::mutex> lock(mutex_);
    return request_queue_.empty();
}

void BatchScheduler::process_next_queued_request() {
    // Must be called with mutex_ already locked
    
    if (request_queue_.empty()) {
        return;
    }
    
    // Find an available slot
    int available_slot_id = -1;
    for (auto& slot : slots_) {
        if (!slot.active) {
            available_slot_id = slot.id;
            slot.active = true;
            slot.token_ids.clear();
            slot.kv_pages.clear();
            slot.num_tokens_generated = 0;
            slot.max_tokens = 0;
            break;
        }
    }
    
    if (available_slot_id >= 0) {
        // Get the next request from the queue (FIFO)
        QueuedRequest request = std::move(request_queue_.front());
        request_queue_.pop();
        
        // Call the callback with the allocated slot
        // Note: We need to unlock before calling the callback to avoid deadlock
        // But we can't unlock here since we're in a lock_guard scope
        // So we'll invoke the callback after this function returns
        // For now, we'll call it directly - the callback should not call back into BatchScheduler
        request.callback(available_slot_id);
    }
}

}  // namespace edgemind
