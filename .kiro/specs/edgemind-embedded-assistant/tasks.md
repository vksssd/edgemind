# Implementation Plan: EdgeMind Embedded AI Assistant

## Overview

This implementation plan breaks down the EdgeMind system into incremental, testable components. The architecture follows a hybrid micro-kernel design with three layers: C++ Engine for LLM inference, Go Orchestrator for service coordination, and Python Interface for audio and early classification. Implementation proceeds bottom-up, starting with core infrastructure, then building each pipeline stage, and finally integrating all components.

## Tasks

- [x] 1. Set up project structure and core infrastructure
  - Create directory structure for multi-language project (go/, cpp/, python/)
  - Set up Go module with dependencies (gRPC, SQLite, MQTT)
  - Set up C++ build system (CMake) with llama.cpp integration
  - Set up Python virtual environment with dependencies (transformers, whisper, piper)
  - Create Protocol Buffers definitions for inter-process communication
  - Generate gRPC stubs for Go, C++, and Python
  - _Requirements: 14.1, 14.2, 14.7_

- [ ] 2. Implement configuration management
  - [x] 2.1 Create YAML configuration schema and parser in Go
    - Define configuration structs for all system parameters
    - Implement YAML loading with validation
    - Implement default configuration generation
    - _Requirements: 14.1, 14.2, 14.3, 14.7_
  
  - [ ]* 2.2 Write property test for configuration validation
    - **Property 70: Configuration validation**
    - **Validates: Requirements 14.3**
  
  - [ ]* 2.3 Write unit tests for configuration edge cases
    - Test missing configuration file creates defaults
    - Test invalid parameters use defaults with logging
    - _Requirements: 14.2, 14.4_

- [ ] 3. Implement Knowledge Graph storage layer
  - [x] 3.1 Create SQLite schema and migrations
    - Implement entities, edges, conversations, facts tables
    - Create indexes for performance
    - Implement schema versioning and migrations
    - _Requirements: 3.1, 3.7, 5.1_
  
  - [x] 3.2 Implement Knowledge Graph manager in Go
    - Create KnowledgeGraphManager with connection pooling
    - Implement entity CRUD operations
    - Implement edge CRUD operations with weight updates
    - Implement transaction support for atomic updates
    - _Requirements: 3.1, 3.7, 5.2, 5.5, 5.6_
  
  - [ ]* 3.3 Write property test for graph persistence latency
    - **Property 21: Graph persistence latency**
    - **Validates: Requirements 3.7**
  
  - [ ]* 3.4 Write property test for edge weight increment
    - **Property 32: Edge weight increment**
    - **Validates: Requirements 5.6**

- [ ] 4. Implement telemetry system
  - [x] 4.1 Create telemetry collector in Go
    - Implement TelemetryCollector with channel-based metrics collection
    - Implement environment variable toggle (EDGEMIND_TELEMETRY)
    - Implement metric batching and periodic flushing
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 8.6_
  
  - [x] 4.2 Implement metric writer with rotation
    - Implement JSON metric serialization
    - Implement file size monitoring and rotation
    - Implement compression of rotated files
    - _Requirements: 8.7, 8.8_
  
  - [ ]* 4.3 Write property test for comprehensive telemetry collection
    - **Property 40: Comprehensive telemetry collection**
    - **Validates: Requirements 8.1, 8.2, 8.3, 8.4, 8.5**
  
  - [ ]* 4.4 Write property test for telemetry environment toggle
    - **Property 41: Telemetry environment toggle**
    - **Validates: Requirements 8.6**
  
  - [ ]* 4.5 Write property test for telemetry file rotation
    - **Property 43: Telemetry file rotation**
    - **Validates: Requirements 8.8**

- [x] 5. Checkpoint - Ensure infrastructure tests pass
  - Ensure all tests pass, ask the user if questions arise.


- [ ] 6. Implement C++ LLM Engine with paged attention
  - [x] 6.1 Create paged attention manager
    - Implement PagedAttentionManager with 256KB page blocks
    - Implement page allocation and deallocation
    - Implement LRU eviction for memory pressure
    - _Requirements: 6.4, 6.5_
  
  - [x] 6.2 Integrate llama.cpp with GPTQ quantization
    - Load Llama-3-8B model with 4-bit GPTQ quantization
    - Load Llama-160M draft model with 8-bit quantization
    - Implement checksum verification on model loading
    - Implement memory-mapped model loading
    - _Requirements: 12.1, 12.2, 12.4, 12.7_
  
  - [x] 6.3 Implement slot-based batch scheduler
    - Create BatchScheduler with 4 slots
    - Implement slot allocation and deallocation
    - Implement FIFO queueing when slots are full
    - _Requirements: 11.1, 11.2, 11.3, 11.6_
  
  - [x] 6.4 Implement speculative decoding
    - Implement draft model token prediction
    - Implement parallel verification of predictions
    - Implement accept/reject logic for predictions
    - Implement adaptive disabling under memory pressure
    - _Requirements: 2.1, 2.2, 2.3, 2.5_
  
  - [x] 6.5 Implement gRPC service interface
    - Implement Generate RPC with streaming responses
    - Implement GetStats RPC for monitoring
    - Implement EvictCache RPC for memory management
    - _Requirements: 1.5, 1.6_
  
  - [ ]* 6.6 Write property test for paged attention block size
    - **Property 37: Paged attention block size**
    - **Validates: Requirements 6.4**
  
  - [ ]* 6.7 Write property test for page deallocation latency
    - **Property 38: Page deallocation latency**
    - **Validates: Requirements 6.5**
  
  - [ ]* 6.8 Write property test for unique slot assignment
    - **Property 54: Unique slot assignment**
    - **Validates: Requirements 11.2**
  
  - [ ]* 6.9 Write property test for FIFO queueing
    - **Property 55: FIFO queueing when full**
    - **Validates: Requirements 11.3**
  
  - [ ]* 6.10 Write property test for batch size limit
    - **Property 58: Batch size limit**
    - **Validates: Requirements 11.6**
  
  - [ ]* 6.11 Write property test for speculation correctness
    - **Property 12: Prediction verification correctness**
    - **Validates: Requirements 2.3**
  
  - [ ]* 6.12 Write unit tests for LLM engine
    - Test model loading with valid and corrupted checksums
    - Test slot allocation and recycling
    - Test speculative decoding speedup measurement
    - _Requirements: 12.4, 2.4_

- [ ] 7. Implement Python classification models
  - [x] 7.1 Create FastText reflex classifier
    - Load FastText model for intent classification
    - Implement classification with confidence scoring
    - Implement <10ms latency optimization
    - _Requirements: 1.1, 1.2_
  
  - [x] 7.2 Create DistilBERT router classifier
    - Load DistilBERT model with 8-bit quantization
    - Implement semantic intent classification
    - Implement 768-dim embedding extraction
    - Implement <200ms latency optimization
    - _Requirements: 1.3, 1.4, 3.5, 5.1_
  
  - [x] 7.3 Implement gRPC service interfaces
    - Implement ReflexClassify RPC
    - Implement RouterClassify RPC with embedding output
    - _Requirements: 1.1, 1.3_
  
  - [ ]* 7.4 Write property test for reflex latency bound
    - **Property 1: Reflex stage latency bound**
    - **Validates: Requirements 1.1**
  
  - [ ]* 7.5 Write property test for reflex p99 latency
    - **Property 2: Reflex stage p99 latency bound**
    - **Validates: Requirements 7.4**
  
  - [ ]* 7.6 Write property test for router latency bound
    - **Property 3: Router stage latency bound**
    - **Validates: Requirements 1.3**
  
  - [ ]* 7.7 Write property test for router p99 latency
    - **Property 4: Router stage p99 latency bound**
    - **Validates: Requirements 7.5**
  
  - [ ]* 7.8 Write unit tests for classification models
    - Test known command patterns for reflex
    - Test semantic routing for router
    - Test embedding dimension is 768
    - _Requirements: 1.1, 1.3, 1.4_

- [ ] 8. Implement Graph-RAG with dynamic edge weighting
  - [-] 8.1 Implement edge weight computation
    - Implement recency score with exponential decay (7-day half-life)
    - Implement frequency score with entity type normalization
    - Implement semantic relevance score using cosine similarity
    - Implement weighted combination (0.3, 0.2, 0.5)
    - _Requirements: 3.2, 3.3, 3.4, 3.5_
  
  - [ ] 8.2 Implement graph traversal for context retrieval
    - Implement priority queue-based traversal
    - Implement weight threshold filtering (0.3)
    - Implement max depth limiting (3 hops)
    - Implement max nodes limiting (10 nodes)
    - _Requirements: 3.1, 3.2, 3.6_
  
  - [ ] 8.3 Implement entity resolution
    - Implement entity extraction using DistilBERT
    - Implement fuzzy matching against existing entities
    - Implement context-based disambiguation
    - Implement new entity creation for low confidence (<0.7)
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_
  
  - [ ] 8.4 Implement graph pruning
    - Implement node count monitoring
    - Implement low-weight node pruning (threshold 0.2)
    - Implement pruning trigger at 10000 nodes
    - _Requirements: 5.7_
  
  - [ ]* 8.5 Write property test for recency exponential decay
    - **Property 17: Recency exponential decay**
    - **Validates: Requirements 3.3**
  
  - [ ]* 8.6 Write property test for frequency normalization
    - **Property 18: Frequency normalization**
    - **Validates: Requirements 3.4**
  
  - [ ]* 8.7 Write property test for context retrieval threshold
    - **Property 20: Context retrieval threshold**
    - **Validates: Requirements 3.6**
  
  - [ ]* 8.8 Write property test for entity disambiguation
    - **Property 29: Context-based disambiguation**
    - **Validates: Requirements 5.3**
  
  - [ ]* 8.9 Write property test for graph pruning
    - **Property 33: Graph pruning**
    - **Validates: Requirements 5.7**
  
  - [ ]* 8.10 Write unit tests for Graph-RAG
    - Test edge weight computation with known values
    - Test entity resolution with ambiguous entities
    - Test graph traversal with known graph structure
    - _Requirements: 3.2, 5.3_

- [ ] 9. Checkpoint - Ensure core components tests pass
  - Ensure all tests pass, ask the user if questions arise.


- [ ] 10. Implement predictive pre-computation engine
  - [ ] 10.1 Implement query pattern analysis
    - Build Markov chain from conversation history
    - Compute transition probabilities
    - Store patterns in query_patterns table
    - _Requirements: 4.1_
  
  - [ ] 10.2 Implement pre-computation scheduling
    - Identify high-probability sequences (>70%)
    - Generate personalized queries using graph context
    - Schedule pre-computation during idle periods
    - _Requirements: 4.1, 4.2, 4.3_
  
  - [ ] 10.3 Implement response cache
    - Create ResponseCache with LRU eviction
    - Implement exact and semantic matching (cosine similarity >0.95)
    - Implement TTL-based expiration (5 minutes)
    - Implement memory-based eviction (trigger at 5GB)
    - _Requirements: 4.4, 4.5_
  
  - [ ] 10.4 Implement idle-time worker
    - Monitor CPU utilization (threshold 80%)
    - Monitor idle duration (threshold 2 seconds)
    - Trigger pre-computation for high-probability queries
    - Pause on high CPU or memory pressure
    - _Requirements: 4.2, 4.6_
  
  - [ ]* 10.5 Write property test for probability threshold
    - **Property 22: High-probability sequence identification**
    - **Validates: Requirements 4.1**
  
  - [ ]* 10.6 Write property test for pre-computed response latency
    - **Property 24: Pre-computed response latency**
    - **Validates: Requirements 4.4**
  
  - [ ]* 10.7 Write property test for LRU eviction
    - **Property 25: Pre-computation LRU eviction**
    - **Validates: Requirements 4.5**
  
  - [ ]* 10.8 Write property test for CPU adaptation
    - **Property 26: Pre-computation CPU adaptation**
    - **Validates: Requirements 4.6**

- [ ] 11. Implement Go orchestrator and pipeline router
  - [ ] 11.1 Create pipeline router
    - Implement three-stage routing logic (Reflex → Router → LLM)
    - Implement early exit for high-confidence reflex results
    - Implement context injection from Graph-RAG
    - _Requirements: 1.2, 1.4, 3.1_
  
  - [ ] 11.2 Implement memory management coordinator
    - Monitor total memory usage
    - Trigger GC and cache eviction at 5.5GB
    - Disable features at 5.8GB (speculative decoding, pre-computation)
    - Reject queries at 6.0GB
    - _Requirements: 6.1, 6.2, 6.3_
  
  - [ ] 11.3 Implement orchestrator gRPC service
    - Implement ProcessQuery RPC with streaming
    - Implement UpdateKnowledgeGraph RPC
    - Implement GetTelemetry RPC
    - Implement ControlDevice RPC for IoT
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_
  
  - [ ]* 11.4 Write property test for reflex early exit
    - **Property 8: Reflex early exit**
    - **Validates: Requirements 1.2**
  
  - [ ]* 11.5 Write property test for memory hard limit
    - **Property 34: Memory hard limit invariant**
    - **Validates: Requirements 6.1**
  
  - [ ]* 11.6 Write property test for soft limit cleanup
    - **Property 35: Soft limit cleanup trigger**
    - **Validates: Requirements 6.2**
  
  - [ ]* 11.7 Write property test for hard limit feature disabling
    - **Property 36: Hard limit feature disabling**
    - **Validates: Requirements 6.3**
  
  - [ ]* 11.8 Write unit tests for orchestrator
    - Test pipeline routing with different query types
    - Test memory threshold triggers
    - Test context injection from Graph-RAG
    - _Requirements: 1.2, 1.4, 6.2, 6.3_

- [ ] 12. Implement MQTT broker for IoT control
  - [ ] 12.1 Integrate embedded MQTT broker
    - Embed Mosquitto broker in Go orchestrator
    - Configure broker on port 1883
    - Implement username/password authentication
    - _Requirements: 10.1, 10.2_
  
  - [ ] 12.2 Implement IoT device control
    - Implement MQTT message publishing for device commands
    - Implement QoS level 1 for all messages
    - Implement message queueing and retry (5 second interval)
    - _Requirements: 10.3, 10.5, 10.6_
  
  - [ ] 12.3 Implement device state synchronization
    - Subscribe to device status topics
    - Update Knowledge_Graph on state changes
    - _Requirements: 10.4_
  
  - [ ]* 12.4 Write property test for MQTT authentication
    - **Property 47: MQTT authentication enforcement**
    - **Validates: Requirements 10.2**
  
  - [ ]* 12.5 Write property test for MQTT QoS level
    - **Property 50: MQTT QoS level**
    - **Validates: Requirements 10.5**
  
  - [ ]* 12.6 Write property test for offline operation
    - **Property 52: Offline IoT operation**
    - **Validates: Requirements 10.7**
  
  - [ ]* 12.7 Write unit tests for MQTT broker
    - Test authentication with valid and invalid credentials
    - Test message publishing and subscription
    - Test offline queueing and retry
    - _Requirements: 10.2, 10.6_

- [ ] 13. Implement Python audio pipeline
  - [ ] 13.1 Create audio capture and playback
    - Implement full-duplex audio processing with PyAudio
    - Configure 16kHz sample rate, mono channel
    - Implement acoustic echo cancellation with speexdsp
    - _Requirements: 9.1, 9.7_
  
  - [ ] 13.2 Implement voice activity detection
    - Implement VAD with spectral energy and zero-crossing rate
    - Implement noise reduction with spectral subtraction
    - Target 95% accuracy on test data
    - _Requirements: 9.2, 9.3_
  
  - [ ] 13.3 Integrate Whisper for speech-to-text
    - Load Whisper small model
    - Implement streaming transcription
    - Target <300ms latency
    - _Requirements: 9.4_
  
  - [ ] 13.4 Integrate Piper for text-to-speech
    - Load Piper en-us model
    - Implement speech synthesis
    - Target <200ms latency
    - _Requirements: 9.6_
  
  - [ ] 13.5 Implement gRPC service interfaces
    - Implement StreamAudio RPC for bidirectional audio
    - Implement Synthesize RPC for TTS
    - _Requirements: 9.1, 9.4, 9.6_
  
  - [ ]* 13.6 Write property test for VAD accuracy
    - **Property 44: VAD accuracy**
    - **Validates: Requirements 9.3**
  
  - [ ]* 13.7 Write property test for transcription latency
    - **Property 45: Transcription latency**
    - **Validates: Requirements 9.4**
  
  - [ ]* 13.8 Write property test for synthesis latency
    - **Property 46: Speech synthesis latency**
    - **Validates: Requirements 9.6**
  
  - [ ]* 13.9 Write unit tests for audio pipeline
    - Test VAD on known audio samples
    - Test echo cancellation effectiveness
    - Test transcription accuracy on LibriSpeech
    - _Requirements: 9.2, 9.3, 9.7_

- [ ] 14. Checkpoint - Ensure integration tests pass
  - Ensure all tests pass, ask the user if questions arise.


- [ ] 15. Implement error handling and recovery
  - [ ] 15.1 Implement memory allocation failure handling
    - Detect allocation failures
    - Log errors with context
    - Trigger cache eviction
    - Disable features if eviction fails
    - _Requirements: 13.1, 13.2_
  
  - [ ] 15.2 Implement component crash recovery
    - Implement LLM engine crash detection and restart (<5 seconds)
    - Implement audio pipeline crash recovery
    - Implement MQTT broker crash recovery
    - Implement circuit breaker pattern for external dependencies
    - _Requirements: 13.3_
  
  - [ ] 15.3 Implement data corruption recovery
    - Implement Knowledge_Graph integrity checking
    - Implement backup and restore mechanism
    - Implement hourly backups with 7-day retention
    - _Requirements: 13.5_
  
  - [ ] 15.4 Implement thermal throttling
    - Monitor CPU temperature
    - Reduce batch size and add delays at 80°C
    - Pause inference at 85°C
    - _Requirements: 13.7_
  
  - [ ] 15.5 Implement graceful degradation
    - Continue without audio if device unavailable
    - Continue without IoT if MQTT fails
    - Retry device initialization periodically
    - _Requirements: 13.6_
  
  - [ ]* 15.6 Write property test for allocation failure recovery
    - **Property 62: Allocation failure recovery**
    - **Validates: Requirements 13.1**
  
  - [ ]* 15.7 Write property test for LLM crash recovery
    - **Property 64: LLM crash recovery**
    - **Validates: Requirements 13.3**
  
  - [ ]* 15.8 Write property test for graph corruption recovery
    - **Property 66: Graph corruption recovery**
    - **Validates: Requirements 13.5**
  
  - [ ]* 15.9 Write unit tests for error handling
    - Test model loading retry with exponential backoff
    - Test circuit breaker state transitions
    - Test graceful degradation scenarios
    - _Requirements: 13.4, 13.6_

- [ ] 16. Implement CPU isolation and real-time configuration
  - [ ] 16.1 Create system configuration scripts
    - Create boot parameter configuration script
    - Create CPU affinity setup script
    - Create ZRAM configuration script
    - _Requirements: 6.6, 7.1, 7.2_
  
  - [ ] 16.2 Implement CPU affinity in processes
    - Set LLM engine affinity to core 2
    - Set audio pipeline affinity to core 3
    - Set real-time priorities (LLM: 60, Audio: 80)
    - _Requirements: 7.1, 7.2, 7.6_
  
  - [ ] 16.3 Implement ZRAM monitoring
    - Monitor compression ratio
    - Log warnings when ratio < 2:1
    - Trigger cache reduction on low ratio
    - _Requirements: 6.6, 6.7_
  
  - [ ]* 16.4 Write property test for ZRAM compression monitoring
    - **Property 39: ZRAM compression monitoring**
    - **Validates: Requirements 6.7**

- [ ] 17. Implement runtime configuration updates
  - [ ] 17.1 Implement SIGHUP signal handler
    - Register signal handler in Go orchestrator
    - Trigger configuration reload on SIGHUP
    - Validate new configuration before applying
    - _Requirements: 14.5, 14.6_
  
  - [ ] 17.2 Implement hot reload for parameters
    - Reload memory limits without restart
    - Reload telemetry settings without restart
    - Reload model paths (requires component restart)
    - _Requirements: 14.6_
  
  - [ ]* 17.3 Write property test for hot configuration reload
    - **Property 72: Hot configuration reload**
    - **Validates: Requirements 14.6**

- [ ] 18. Implement end-to-end integration and wiring
  - [ ] 18.1 Wire audio pipeline to orchestrator
    - Connect audio transcription to reflex stage
    - Connect TTS synthesis to orchestrator responses
    - Implement full-duplex audio flow
    - _Requirements: 9.5, 1.1_
  
  - [ ] 18.2 Wire classification stages to orchestrator
    - Connect reflex classifier to orchestrator
    - Connect router classifier to orchestrator
    - Implement pipeline stage transitions
    - _Requirements: 1.1, 1.2, 1.3, 1.4_
  
  - [ ] 18.3 Wire LLM engine to orchestrator
    - Connect orchestrator to LLM engine gRPC service
    - Implement context injection from Graph-RAG
    - Implement response streaming
    - _Requirements: 1.5, 1.6, 3.1_
  
  - [ ] 18.4 Wire Graph-RAG to orchestrator
    - Connect entity resolution to query processing
    - Connect context retrieval to LLM prompts
    - Connect device state updates to graph
    - _Requirements: 3.1, 3.2, 10.4_
  
  - [ ] 18.5 Wire telemetry to all components
    - Instrument all pipeline stages with latency metrics
    - Instrument memory usage monitoring
    - Instrument throughput metrics
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_
  
  - [ ]* 18.6 Write integration test for voice query flow
    - Test audio → VAD → Whisper → Reflex → Response → Piper → Audio
    - Verify end-to-end latency targets
    - _Requirements: 9.1, 9.4, 1.1, 9.6_
  
  - [ ]* 18.7 Write integration test for IoT control flow
    - Test voice command → Intent → MQTT → Device state → Graph update
    - Verify offline operation
    - _Requirements: 10.3, 10.4, 10.7_
  
  - [ ]* 18.8 Write integration test for pre-computation flow
    - Test query sequence → Pattern analysis → Pre-computation → Cache hit
    - Verify <50ms cache hit latency
    - _Requirements: 4.1, 4.2, 4.4_
  
  - [ ]* 18.9 Write property test for LLM throughput
    - **Property 6: LLM throughput bound**
    - **Validates: Requirements 1.6**
  
  - [ ]* 18.10 Write property test for batched throughput
    - **Property 57: Batched throughput**
    - **Validates: Requirements 11.5**
  
  - [ ]* 18.11 Write property test for reflex end-to-end latency
    - **Property 7: Reflex end-to-end latency**
    - **Validates: Requirements 1.7**

- [ ] 19. Create deployment and startup scripts
  - [ ] 19.1 Create systemd service files
    - Create service file for LLM engine
    - Create service file for Go orchestrator
    - Create service file for Python services
    - Configure dependencies and restart policies
    - _Requirements: 14.1_
  
  - [ ] 19.2 Create installation script
    - Install system dependencies
    - Configure kernel parameters
    - Set up ZRAM
    - Download and verify model files
    - Create default configuration
    - _Requirements: 14.2, 6.6, 7.1_
  
  - [ ] 19.3 Create health check script
    - Check all services are running
    - Check memory usage is within limits
    - Check latency targets are being met
    - _Requirements: 6.1, 7.4, 7.5_

- [ ] 20. Final checkpoint - Comprehensive system testing
  - Run full test suite (unit + property + integration)
  - Run performance benchmarks and verify targets
  - Run 24-hour stress test
  - Verify memory stays under 6GB
  - Verify latency targets (Reflex <10ms, Router <200ms, LLM TTFT <1.2s)
  - Verify throughput targets (>5 tps single, >4 tps batched)
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional property-based and integration tests that can be skipped for faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation at major milestones
- Property tests validate universal correctness properties with minimum 100 iterations
- Unit tests validate specific examples, edge cases, and error conditions
- The implementation follows a bottom-up approach: infrastructure → components → integration
- Multi-language architecture: C++ for LLM inference, Go for orchestration, Python for audio/classification
- All inter-process communication uses gRPC with Protocol Buffers
