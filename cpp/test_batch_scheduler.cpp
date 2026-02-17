#include "batch_scheduler.h"
#include <cassert>
#include <iostream>
#include <thread>
#include <chrono>
#include <vector>
#include <atomic>

using namespace edgemind;

// Test 1: Basic slot allocation and deallocation
void test_basic_allocation() {
    std::cout << "Test 1: Basic slot allocation and deallocation..." << std::endl;
    
    BatchScheduler scheduler;
    
    // Initially, all slots should be available
    assert(scheduler.has_available_slot());
    assert(scheduler.get_active_slots().empty());
    
    // Allocate first slot
    auto slot1 = scheduler.allocate_slot();
    assert(slot1.has_value());
    assert(slot1.value() == 0);
    
    // Check active slots
    auto active = scheduler.get_active_slots();
    assert(active.size() == 1);
    assert(active[0] == 0);
    
    // Free the slot
    scheduler.free_slot(slot1.value());
    assert(scheduler.get_active_slots().empty());
    assert(scheduler.has_available_slot());
    
    std::cout << "  ✓ Basic allocation and deallocation works" << std::endl;
}

// Test 2: Allocate all 4 slots
void test_all_slots_allocation() {
    std::cout << "Test 2: Allocate all 4 slots..." << std::endl;
    
    BatchScheduler scheduler;
    std::vector<int> allocated_slots;
    
    // Allocate all 4 slots
    for (int i = 0; i < BatchScheduler::MAX_SLOTS; ++i) {
        auto slot = scheduler.allocate_slot();
        assert(slot.has_value());
        allocated_slots.push_back(slot.value());
    }
    
    // Verify all slots are allocated
    assert(allocated_slots.size() == 4);
    assert(!scheduler.has_available_slot());
    
    // Try to allocate one more - should fail
    auto extra_slot = scheduler.allocate_slot();
    assert(!extra_slot.has_value());
    
    // Free all slots
    for (int slot_id : allocated_slots) {
        scheduler.free_slot(slot_id);
    }
    
    assert(scheduler.has_available_slot());
    assert(scheduler.get_active_slots().empty());
    
    std::cout << "  ✓ All 4 slots can be allocated and freed" << std::endl;
}

// Test 3: FIFO queueing when slots are full
void test_fifo_queueing() {
    std::cout << "Test 3: FIFO queueing when slots are full..." << std::endl;
    
    BatchScheduler scheduler;
    std::vector<int> allocated_slots;
    std::vector<int> callback_order;
    std::atomic<int> callback_count{0};
    
    // Allocate all 4 slots
    for (int i = 0; i < BatchScheduler::MAX_SLOTS; ++i) {
        auto slot = scheduler.allocate_slot();
        assert(slot.has_value());
        allocated_slots.push_back(slot.value());
    }
    
    // Queue 3 requests
    for (int i = 0; i < 3; ++i) {
        int request_num = i;
        scheduler.enqueue_request([&callback_order, &callback_count, request_num](int slot_id) {
            callback_order.push_back(request_num);
            callback_count++;
        });
    }
    
    assert(scheduler.get_queue_size() == 3);
    assert(!scheduler.is_queue_empty());
    
    // Free first slot - should trigger first queued request
    scheduler.free_slot(allocated_slots[0]);
    assert(callback_count == 1);
    assert(callback_order[0] == 0);
    assert(scheduler.get_queue_size() == 2);
    
    // Free second slot - should trigger second queued request
    scheduler.free_slot(allocated_slots[1]);
    assert(callback_count == 2);
    assert(callback_order[1] == 1);
    assert(scheduler.get_queue_size() == 1);
    
    // Free third slot - should trigger third queued request
    scheduler.free_slot(allocated_slots[2]);
    assert(callback_count == 3);
    assert(callback_order[2] == 2);
    assert(scheduler.get_queue_size() == 0);
    assert(scheduler.is_queue_empty());
    
    std::cout << "  ✓ FIFO queueing works correctly" << std::endl;
}

// Test 4: Unique slot assignment
void test_unique_slot_assignment() {
    std::cout << "Test 4: Unique slot assignment..." << std::endl;
    
    BatchScheduler scheduler;
    std::vector<int> allocated_slots;
    
    // Allocate all slots
    for (int i = 0; i < BatchScheduler::MAX_SLOTS; ++i) {
        auto slot = scheduler.allocate_slot();
        assert(slot.has_value());
        allocated_slots.push_back(slot.value());
    }
    
    // Verify all slots are unique
    for (size_t i = 0; i < allocated_slots.size(); ++i) {
        for (size_t j = i + 1; j < allocated_slots.size(); ++j) {
            assert(allocated_slots[i] != allocated_slots[j]);
        }
    }
    
    // Verify slot IDs are in valid range
    for (int slot_id : allocated_slots) {
        assert(slot_id >= 0 && slot_id < BatchScheduler::MAX_SLOTS);
    }
    
    std::cout << "  ✓ All allocated slots are unique" << std::endl;
}

// Test 5: Get slot by ID
void test_get_slot() {
    std::cout << "Test 5: Get slot by ID..." << std::endl;
    
    BatchScheduler scheduler;
    
    auto slot_id = scheduler.allocate_slot();
    assert(slot_id.has_value());
    
    Slot* slot = scheduler.get_slot(slot_id.value());
    assert(slot != nullptr);
    assert(slot->id == slot_id.value());
    assert(slot->active == true);
    
    // Test invalid slot ID
    Slot* invalid_slot = scheduler.get_slot(999);
    assert(invalid_slot == nullptr);
    
    std::cout << "  ✓ Get slot by ID works correctly" << std::endl;
}

// Test 6: Concurrent access (thread safety)
void test_thread_safety() {
    std::cout << "Test 6: Thread safety..." << std::endl;
    
    BatchScheduler scheduler;
    std::atomic<int> successful_allocations{0};
    std::atomic<int> failed_allocations{0};
    
    // Create 10 threads trying to allocate slots
    std::vector<std::thread> threads;
    for (int i = 0; i < 10; ++i) {
        threads.emplace_back([&scheduler, &successful_allocations, &failed_allocations]() {
            auto slot = scheduler.allocate_slot();
            if (slot.has_value()) {
                successful_allocations++;
                std::this_thread::sleep_for(std::chrono::milliseconds(10));
                scheduler.free_slot(slot.value());
            } else {
                failed_allocations++;
            }
        });
    }
    
    // Wait for all threads
    for (auto& thread : threads) {
        thread.join();
    }
    
    // Should have exactly 4 successful allocations (MAX_SLOTS)
    // and 6 failed allocations
    assert(successful_allocations == 4);
    assert(failed_allocations == 6);
    
    // All slots should be free now
    assert(scheduler.has_available_slot());
    assert(scheduler.get_active_slots().empty());
    
    std::cout << "  ✓ Thread safety verified" << std::endl;
}

// Test 7: Queue with immediate slot availability
void test_queue_with_available_slot() {
    std::cout << "Test 7: Queue behavior with available slots..." << std::endl;
    
    BatchScheduler scheduler;
    
    // With slots available, we can still use the queue
    // but typically we'd allocate directly
    assert(scheduler.has_available_slot());
    
    std::atomic<bool> callback_called{false};
    scheduler.enqueue_request([&callback_called](int slot_id) {
        callback_called = true;
    });
    
    assert(scheduler.get_queue_size() == 1);
    
    // Allocate and free a slot to trigger queue processing
    auto slot = scheduler.allocate_slot();
    scheduler.free_slot(slot.value());
    
    assert(callback_called);
    assert(scheduler.get_queue_size() == 0);
    
    std::cout << "  ✓ Queue works even with available slots" << std::endl;
}

// Test 8: Slot recycling
void test_slot_recycling() {
    std::cout << "Test 8: Slot recycling..." << std::endl;
    
    BatchScheduler scheduler;
    
    // Allocate and free the same slot multiple times
    for (int i = 0; i < 10; ++i) {
        auto slot = scheduler.allocate_slot();
        assert(slot.has_value());
        
        Slot* slot_ptr = scheduler.get_slot(slot.value());
        assert(slot_ptr != nullptr);
        assert(slot_ptr->active);
        
        scheduler.free_slot(slot.value());
        
        // After freeing, slot should be inactive
        assert(!slot_ptr->active);
    }
    
    std::cout << "  ✓ Slots can be recycled multiple times" << std::endl;
}

int main() {
    std::cout << "Running BatchScheduler tests..." << std::endl;
    std::cout << std::endl;
    
    try {
        test_basic_allocation();
        test_all_slots_allocation();
        test_fifo_queueing();
        test_unique_slot_assignment();
        test_get_slot();
        test_thread_safety();
        test_queue_with_available_slot();
        test_slot_recycling();
        
        std::cout << std::endl;
        std::cout << "✓ All tests passed!" << std::endl;
        return 0;
    } catch (const std::exception& e) {
        std::cerr << "✗ Test failed with exception: " << e.what() << std::endl;
        return 1;
    }
}
