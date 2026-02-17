# BatchScheduler Usage Guide

## Overview

The `BatchScheduler` implements slot-based continuous batching with FIFO queueing for the EdgeMind LLM Engine. It manages 4 concurrent query slots and automatically queues additional requests when all slots are occupied.

## Features

- **4 Concurrent Slots**: Supports up to 4 simultaneous queries (MAX_SLOTS = 4)
- **Slot Allocation**: Thread-safe allocation and deallocation of KV cache slots
- **FIFO Queueing**: Automatic queueing when slots are full, with first-in-first-out processing
- **Automatic Assignment**: When a slot is freed, the next queued request is automatically assigned
- **Thread Safety**: All operations are protected by mutex for concurrent access

## Basic Usage

### 1. Direct Slot Allocation

When slots are available, allocate directly:

```cpp
BatchScheduler scheduler;

// Try to allocate a slot
auto slot_id = scheduler.allocate_slot();
if (slot_id.has_value()) {
    // Use the slot for inference
    Slot* slot = scheduler.get_slot(slot_id.value());
    
    // ... perform inference ...
    
    // Free the slot when done
    scheduler.free_slot(slot_id.value());
} else {
    // All slots are full - need to queue or reject
}
```

### 2. Queueing Requests

When all slots are full, queue the request:

```cpp
BatchScheduler scheduler;

// Check if slots are available
if (scheduler.has_available_slot()) {
    // Allocate directly
    auto slot_id = scheduler.allocate_slot();
    // ... use slot ...
} else {
    // Queue the request with a callback
    int request_id = scheduler.enqueue_request([](int slot_id) {
        // This callback is invoked when a slot becomes available
        std::cout << "Request assigned to slot " << slot_id << std::endl;
        
        // Perform inference with the allocated slot
        // Note: The slot is already marked as active
    });
    
    std::cout << "Request " << request_id << " queued" << std::endl;
}
```

### 3. Automatic Queue Processing

When a slot is freed, the scheduler automatically processes the next queued request:

```cpp
// Slot 0 is in use
auto slot_id = scheduler.allocate_slot();  // Returns 0

// All other slots are full, so queue a request
bool callback_invoked = false;
scheduler.enqueue_request([&callback_invoked](int slot_id) {
    callback_invoked = true;
    std::cout << "Queued request got slot " << slot_id << std::endl;
});

// Free slot 0 - this automatically assigns it to the queued request
scheduler.free_slot(slot_id.value());

// callback_invoked is now true
```

## API Reference

### Core Methods

#### `std::optional<int> allocate_slot()`
Allocates an available slot for a new query.
- **Returns**: Slot ID (0-3) if available, `std::nullopt` if all slots are full
- **Thread-safe**: Yes

#### `void free_slot(int slot_id)`
Frees a slot and automatically assigns it to the next queued request if any.
- **Parameters**: `slot_id` - The slot ID to free (0-3)
- **Thread-safe**: Yes
- **Side effect**: Processes next queued request if queue is not empty

#### `int enqueue_request(std::function<void(int)> callback)`
Queues a request when all slots are full.
- **Parameters**: `callback` - Function to call when a slot becomes available
- **Returns**: Request ID for tracking
- **Thread-safe**: Yes
- **Note**: Callback receives the allocated slot ID as parameter

### Query Methods

#### `bool has_available_slot() const`
Checks if any slot is available.
- **Returns**: `true` if at least one slot is free
- **Thread-safe**: Yes

#### `std::vector<int> get_active_slots() const`
Gets list of currently active slot IDs.
- **Returns**: Vector of active slot IDs
- **Thread-safe**: Yes

#### `Slot* get_slot(int slot_id)`
Gets pointer to a slot by ID.
- **Parameters**: `slot_id` - The slot ID (0-3)
- **Returns**: Pointer to slot, or `nullptr` if invalid ID
- **Thread-safe**: Yes

#### `size_t get_queue_size() const`
Gets the number of queued requests.
- **Returns**: Number of requests in queue
- **Thread-safe**: Yes

#### `bool is_queue_empty() const`
Checks if the queue is empty.
- **Returns**: `true` if no requests are queued
- **Thread-safe**: Yes

## Requirements Satisfied

This implementation satisfies the following EdgeMind requirements:

- **Requirement 11.1**: Batch queries using slot-based scheduling
- **Requirement 11.2**: Assign each query to an available KV cache slot
- **Requirement 11.3**: Queue incoming queries with FIFO ordering when slots are full
- **Requirement 11.6**: Reject new queries with backpressure signal when batch size exceeds 4

## Example: Complete Request Flow

```cpp
#include "batch_scheduler.h"
#include <iostream>

void process_query(BatchScheduler& scheduler, const std::string& query) {
    auto slot_id = scheduler.allocate_slot();
    
    if (slot_id.has_value()) {
        // Direct allocation
        std::cout << "Query '" << query << "' allocated to slot " 
                  << slot_id.value() << std::endl;
        
        // Simulate inference
        Slot* slot = scheduler.get_slot(slot_id.value());
        // ... perform inference ...
        
        // Free slot
        scheduler.free_slot(slot_id.value());
    } else {
        // Queue the request
        std::cout << "All slots full, queueing query '" << query << "'" << std::endl;
        
        scheduler.enqueue_request([query](int slot_id) {
            std::cout << "Queued query '" << query << "' assigned to slot " 
                      << slot_id << std::endl;
            // ... perform inference ...
            // Note: Must free slot when done
        });
    }
}

int main() {
    BatchScheduler scheduler;
    
    // Process 6 queries (4 direct, 2 queued)
    for (int i = 0; i < 6; ++i) {
        process_query(scheduler, "Query " + std::to_string(i));
    }
    
    return 0;
}
```

## Thread Safety

All public methods are thread-safe and can be called from multiple threads concurrently. The implementation uses a mutex to protect internal state.

## Performance Characteristics

- **Slot allocation**: O(n) where n = MAX_SLOTS (4), effectively O(1)
- **Slot deallocation**: O(n) for finding free slot + O(1) for queue pop
- **Queue operations**: O(1) for enqueue, O(1) for dequeue
- **Memory overhead**: Fixed size array of 4 slots + dynamic queue

## Testing

Comprehensive tests are available in `test_batch_scheduler.cpp`:

```bash
# Build and run tests
cd cpp
c++ -std=c++17 -I include -o build_batch_scheduler_test/test_batch_scheduler \
    test_batch_scheduler.cpp src/batch_scheduler.cpp src/paged_attention.cpp -lpthread
./build_batch_scheduler_test/test_batch_scheduler
```

Tests cover:
- Basic allocation and deallocation
- All 4 slots allocation
- FIFO queueing behavior
- Unique slot assignment
- Thread safety
- Slot recycling
