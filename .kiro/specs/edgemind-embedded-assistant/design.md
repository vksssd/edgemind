# Design Document: EdgeMind Embedded AI Assistant

## Overview

EdgeMind is a sophisticated embedded AI assistant architected for complete offline operation on Raspberry Pi 4 Model B (8GB RAM). The system employs a three-stage hybrid intelligence pipeline that balances response latency with reasoning capability, achieving sub-500ms responses for common queries while maintaining rich conversational ability for complex interactions.

### Design Philosophy

The architecture follows three core principles:

1. **Latency-Aware Intelligence Staging**: Queries are processed through progressively sophisticated models (FastText → DistilBERT → Llama-3-8B), with early exit when simpler models suffice
2. **Memory-Conscious Design**: Every component operates within strict memory budgets using techniques like paged attention, quantization, and dynamic feature degradation
3. **Predictive Personalization**: Graph-RAG with dynamic edge weighting learns user patterns to pre-compute likely queries and personalize responses

### Key Performance Targets

- **Reflex Stage**: <10ms (p50), <15ms (p99)
- **Router Stage**: <200ms (p50), <250ms (p99)  
- **LLM TTFT**: <1.2s
- **LLM Throughput**: >5 tokens/sec (single query), >4 tokens/sec (batched)
- **Memory Cap**: 6GB hard limit
- **Pre-computation Threshold**: 70% probability for query prediction

### Technology Stack

- **C++ Engine**: llama.cpp with paged attention, GPTQ quantization, speculative decoding
- **Go Orchestrator**: Service coordination, state management, MQTT broker
- **Python Interface**: Audio processing (Whisper, Piper), FastText/DistilBERT inference
- **Storage**: SQLite for knowledge graph, memory-mapped model files
- **IPC**: Unix domain sockets for low-latency inter-process communication


## Architecture

### System Architecture Diagram

```mermaid
graph TB
    subgraph "Python Layer - Audio & Early Classification"
        Audio[Audio Pipeline<br/>Whisper + Piper]
        Reflex[Reflex Stage<br/>FastText <10ms]
        Router[Router Stage<br/>DistilBERT <200ms]
    end
    
    subgraph "Go Layer - Orchestration"
        Orchestrator[Go Orchestrator<br/>State Management]
        MQTT[MQTT Broker<br/>IoT Control]
        Telemetry[Telemetry System]
        PreComp[Pre-computation Engine]
    end
    
    subgraph "C++ Layer - LLM Inference"
        LLM[LLM Engine<br/>Llama-3-8B GPTQ]
        Draft[Draft Model<br/>Llama-160M]
        PagedAttn[Paged Attention<br/>256KB blocks]
        Batch[Continuous Batching<br/>Slot Scheduler]
    end
    
    subgraph "Storage Layer"
        KG[(Knowledge Graph<br/>SQLite)]
        Models[(Model Files<br/>mmap)]
        Config[(Config<br/>YAML)]
    end
    
    Audio -->|transcribed text| Reflex
    Reflex -->|high confidence| Orchestrator
    Reflex -->|low confidence| Router
    Router -->|semantic routing| Orchestrator
    Orchestrator -->|complex query| LLM
    Orchestrator -->|IoT command| MQTT
    Orchestrator -->|context lookup| KG
    LLM -->|uses| Draft
    LLM -->|uses| PagedAttn
    LLM -->|uses| Batch
    Orchestrator -->|metrics| Telemetry
    PreComp -->|reads patterns| KG
    PreComp -->|triggers| LLM
    Orchestrator -->|response| Audio
```

### Three-Stage Intelligence Pipeline

#### Stage 1: Reflex (FastText)

**Purpose**: Instant classification of strict command patterns

**Algorithm**:
```
function reflex_classify(text):
    tokens = tokenize(text)
    embedding = fasttext_embed(tokens)  // 300-dim vector
    logits = linear_classifier(embedding)
    confidence, intent = softmax_max(logits)
    
    if confidence > 0.95:
        return (intent, EXECUTE_DIRECTLY)
    else:
        return (None, PASS_TO_ROUTER)
```

**Characteristics**:
- Model size: ~50MB (compressed)
- Latency: <10ms on Cortex-A72
- Use cases: "turn on lights", "set timer", "what time is it"
- No context awareness - pure pattern matching

#### Stage 2: Router (DistilBERT)

**Purpose**: Semantic intent classification with context awareness

**Algorithm**:
```
function router_classify(text, context_embedding):
    tokens = tokenize(text)
    input_ids = encode(tokens)
    
    // DistilBERT forward pass (6 layers, 768-dim)
    hidden_states = distilbert_forward(input_ids)
    cls_embedding = hidden_states[0]  // [CLS] token
    
    // Combine with context
    combined = concat(cls_embedding, context_embedding)
    logits = router_head(combined)
    
    intent, confidence = softmax_max(logits)
    
    if intent == "REASONING_REQUIRED":
        return INVOKE_LLM
    else:
        return (intent, EXECUTE_HANDLER)
```

**Characteristics**:
- Model size: ~250MB (8-bit quantized)
- Latency: <200ms
- Use cases: Semantic search, ambiguous queries, context-dependent commands
- Produces 768-dim embeddings for Graph-RAG

#### Stage 3: Reasoning (Llama-3-8B)

**Purpose**: Open-ended generation with full reasoning capability

**Algorithm** (with speculative decoding):
```
function llm_generate(prompt, max_tokens):
    // Encode prompt
    input_ids = tokenize(prompt)
    kv_cache = initialize_kv_cache()
    
    // Prefill phase
    logits = llm_forward(input_ids, kv_cache)
    next_token = sample(logits[-1])
    output = [next_token]
    
    // Decode phase with speculation
    while len(output) < max_tokens:
        // Draft model predicts K tokens
        draft_tokens = draft_model_predict(next_token, K=4)
        
        // Verify in parallel
        verify_logits = llm_forward_batch(draft_tokens, kv_cache)
        
        // Accept/reject
        accepted = []
        for i, (draft, logit) in enumerate(zip(draft_tokens, verify_logits)):
            if sample(logit) == draft:
                accepted.append(draft)
            else:
                break
        
        if len(accepted) == 0:
            // Fallback to normal decoding
            next_token = sample(verify_logits[0])
            accepted = [next_token]
        
        output.extend(accepted)
        next_token = accepted[-1]
    
    return output
```

**Characteristics**:
- Model size: ~4.5GB (4-bit GPTQ)
- TTFT: <1.2s
- Throughput: >5 tokens/sec
- Speculative decoding speedup: 1.5-2.0x


### Graph-RAG with Dynamic Edge Weighting

#### Knowledge Graph Schema

```
Nodes:
  - Entity: {id, type, name, embedding[768], created_at, last_accessed}
  - Conversation: {id, timestamp, summary_embedding[768]}
  - Fact: {id, subject_id, predicate, object_id, confidence, source}

Edges:
  - References: {from_id, to_id, weight, last_updated}
  - Follows: {conv_id, next_conv_id, weight}
  - Contains: {conv_id, entity_id, weight}
```

#### Dynamic Edge Weighting Algorithm

Edge weights combine three factors: recency, frequency, and semantic relevance.

```
function compute_edge_weight(edge, query_embedding, current_time):
    // Recency component (exponential decay, half-life = 7 days)
    days_since_update = (current_time - edge.last_updated) / 86400
    recency_score = exp(-0.693 * days_since_update / 7.0)
    
    // Frequency component (normalized by entity type)
    type_avg_freq = get_avg_frequency(edge.to_node.type)
    frequency_score = min(edge.access_count / type_avg_freq, 2.0) / 2.0
    
    // Semantic relevance (cosine similarity)
    relevance_score = cosine_similarity(
        query_embedding,
        edge.to_node.embedding
    )
    
    // Weighted combination (tunable parameters)
    weight = (
        0.3 * recency_score +
        0.2 * frequency_score +
        0.5 * relevance_score
    )
    
    return weight
```

#### Graph Traversal for Context Retrieval

```
function retrieve_context(query, max_nodes=10):
    // Get query embedding from Router stage
    query_embedding = distilbert_embed(query)
    
    // Resolve entities in query
    entities = extract_entities(query)
    seed_nodes = [resolve_entity(e) for e in entities]
    
    // Priority queue for weighted traversal
    pq = PriorityQueue()
    visited = Set()
    context_nodes = []
    
    // Initialize with seed nodes
    for node in seed_nodes:
        pq.push((1.0, node, 0))  // (weight, node, depth)
    
    while not pq.empty() and len(context_nodes) < max_nodes:
        weight, node, depth = pq.pop()
        
        if node in visited or depth > 3:
            continue
        
        visited.add(node)
        
        if weight > 0.3:  // Threshold
            context_nodes.append((node, weight))
        
        // Expand neighbors
        for edge in node.outgoing_edges:
            edge_weight = compute_edge_weight(
                edge, query_embedding, current_time()
            )
            combined_weight = weight * edge_weight
            pq.push((combined_weight, edge.to_node, depth + 1))
    
    // Sort by weight and return
    context_nodes.sort(key=lambda x: x[1], reverse=True)
    return context_nodes
```

#### Entity Resolution

```
function resolve_entity(entity_text, context_embedding):
    // Fuzzy match against existing entities
    candidates = fuzzy_search(entity_text, max_distance=2)
    
    if len(candidates) == 0:
        // Create new entity
        return create_entity(entity_text, context_embedding)
    
    if len(candidates) == 1:
        return candidates[0]
    
    // Disambiguate using context
    scores = []
    for candidate in candidates:
        score = cosine_similarity(
            context_embedding,
            candidate.embedding
        )
        scores.append((score, candidate))
    
    best_score, best_candidate = max(scores)
    
    if best_score > 0.7:
        return best_candidate
    else:
        // Ambiguous - create new entity
        return create_entity(entity_text, context_embedding)
```


### Predictive Pre-Computation

#### Query Sequence Analysis

```
function analyze_query_patterns():
    // Build Markov chain from conversation history
    conversations = load_recent_conversations(days=30)
    transition_counts = defaultdict(lambda: defaultdict(int))
    
    for conv in conversations:
        queries = extract_queries(conv)
        for i in range(len(queries) - 1):
            current_intent = classify_intent(queries[i])
            next_intent = classify_intent(queries[i + 1])
            transition_counts[current_intent][next_intent] += 1
    
    // Compute transition probabilities
    transition_probs = {}
    for current, nexts in transition_counts.items():
        total = sum(nexts.values())
        transition_probs[current] = {
            next_intent: count / total
            for next_intent, count in nexts.items()
        }
    
    return transition_probs
```

#### Pre-Computation Scheduling

```
function schedule_precomputation(current_query, transition_probs):
    current_intent = classify_intent(current_query)
    
    // Find high-probability next queries
    if current_intent not in transition_probs:
        return []
    
    candidates = []
    for next_intent, prob in transition_probs[current_intent].items():
        if prob > 0.7:  // 70% threshold
            // Generate representative query for intent
            template_query = get_intent_template(next_intent)
            
            // Personalize using graph traversal
            context = retrieve_context(current_query)
            personalized_query = personalize_template(
                template_query, context
            )
            
            candidates.append((personalized_query, prob))
    
    return candidates
```

#### Idle-Time Pre-Computation

```
function precomputation_worker():
    while true:
        // Wait for idle period
        wait_for_idle(cpu_threshold=0.8, duration=2.0)
        
        // Check memory budget
        if get_memory_usage() > 5.0 * GB:
            continue
        
        // Get pre-computation candidates
        recent_query = get_last_query()
        candidates = schedule_precomputation(
            recent_query, 
            global_transition_probs
        )
        
        // Pre-compute responses
        for query, prob in candidates:
            if not is_idle():
                break
            
            // Generate and cache response
            response = llm_generate(query, max_tokens=100)
            cache_response(query, response, ttl=300)  // 5 min TTL
            
            // Update telemetry
            record_precomputation(query, prob)
```


## Components and Interfaces

### C++ LLM Engine

**Responsibilities**:
- Load and manage quantized models (Llama-3-8B, Llama-160M)
- Execute inference with paged attention
- Implement speculative decoding
- Manage continuous batching with slot scheduler

**Interface** (Unix domain socket, Protocol Buffers):
```protobuf
service LLMEngine {
    rpc Generate(GenerateRequest) returns (stream GenerateResponse);
    rpc GetStats(StatsRequest) returns (StatsResponse);
    rpc EvictCache(EvictRequest) returns (EvictResponse);
}

message GenerateRequest {
    string prompt = 1;
    int32 max_tokens = 2;
    float temperature = 3;
    int32 top_k = 4;
    repeated float context_embedding = 5;  // Optional RAG context
}

message GenerateResponse {
    string token = 1;
    bool is_final = 2;
    float confidence = 3;
    int32 tokens_generated = 4;
}

message StatsResponse {
    float tokens_per_second = 1;
    int64 memory_used_bytes = 2;
    int32 active_slots = 3;
    float speculation_acceptance_rate = 4;
}
```

**Key Methods**:
- `load_model(path, quantization)`: Memory-map model weights
- `allocate_slot()`: Assign KV cache slot for new query
- `free_slot(slot_id)`: Release slot and return to pool
- `speculative_decode(prompt, draft_model)`: Generate with speculation
- `evict_pages(num_pages)`: Free least-recently-used attention pages

### Go Orchestrator

**Responsibilities**:
- Route queries through three-stage pipeline
- Manage knowledge graph operations
- Coordinate pre-computation scheduling
- Handle MQTT broker for IoT control
- Collect and export telemetry

**Interface** (gRPC):
```protobuf
service Orchestrator {
    rpc ProcessQuery(QueryRequest) returns (stream QueryResponse);
    rpc UpdateKnowledgeGraph(KGUpdateRequest) returns (KGUpdateResponse);
    rpc GetTelemetry(TelemetryRequest) returns (TelemetryResponse);
    rpc ControlDevice(DeviceControlRequest) returns (DeviceControlResponse);
}

message QueryRequest {
    string text = 1;
    string user_id = 2;
    map<string, string> context = 3;
}

message QueryResponse {
    string text = 1;
    string stage = 2;  // "reflex", "router", "llm"
    float latency_ms = 3;
    repeated string entities = 4;
}
```

**Key Components**:
- `PipelineRouter`: Manages stage transitions
- `KnowledgeGraphManager`: SQLite operations with connection pooling
- `PreComputationScheduler`: Analyzes patterns and triggers pre-computation
- `MQTTBroker`: Embedded Mosquitto broker
- `TelemetryCollector`: Aggregates metrics from all components

### Python Interface

**Responsibilities**:
- Audio capture and playback (PyAudio)
- Acoustic echo cancellation (speexdsp)
- Speech-to-text (Whisper)
- Text-to-speech (Piper)
- Reflex classification (FastText)
- Router classification (DistilBERT via transformers)

**Interface** (gRPC):
```protobuf
service AudioInterface {
    rpc StreamAudio(stream AudioChunk) returns (stream TranscriptChunk);
    rpc Synthesize(SynthesizeRequest) returns (stream AudioChunk);
}

service ClassificationInterface {
    rpc ReflexClassify(TextRequest) returns (ClassificationResponse);
    rpc RouterClassify(TextRequest) returns (RouterResponse);
}

message AudioChunk {
    bytes data = 1;
    int32 sample_rate = 2;
}

message TranscriptChunk {
    string text = 1;
    float confidence = 2;
    bool is_final = 3;
}

message RouterResponse {
    string intent = 1;
    float confidence = 2;
    repeated float embedding = 3;  // 768-dim for Graph-RAG
}
```

**Key Components**:
- `AudioPipeline`: Full-duplex processing with VAD
- `WhisperTranscriber`: Streaming transcription
- `PiperSynthesizer`: Low-latency TTS
- `ReflexClassifier`: FastText wrapper
- `RouterClassifier`: DistilBERT wrapper with embedding extraction


### Memory Management Components

#### Paged Attention Manager

**Design**: Attention KV cache is divided into fixed-size pages (256KB each) that can be allocated and freed independently.

```cpp
class PagedAttentionManager {
public:
    struct Page {
        void* data;
        size_t size;
        uint64_t last_access_time;
        int slot_id;
    };
    
    // Allocate pages for a new sequence
    std::vector<Page*> allocate_pages(int num_pages);
    
    // Free pages when sequence completes
    void free_pages(std::vector<Page*> pages);
    
    // Evict least-recently-used pages
    int evict_lru_pages(int num_pages);
    
    // Get memory statistics
    MemoryStats get_stats();
    
private:
    std::vector<Page> page_pool_;
    std::priority_queue<Page*, std::vector<Page*>, LRUComparator> lru_queue_;
    std::mutex mutex_;
};
```

**Characteristics**:
- Page size: 256KB (optimal for L2 cache)
- Total pages: ~20,000 (5GB / 256KB)
- Allocation time: <1ms
- Eviction time: <10ms

#### ZRAM Configuration

**Setup**:
```bash
# Create 2GB ZRAM device with LZ4 compression
modprobe zram
echo lz4 > /sys/block/zram0/comp_algorithm
echo 2G > /sys/block/zram0/disksize
mkswap /dev/zram0
swapon -p 10 /dev/zram0  # Priority 10
```

**Monitoring**:
```
function monitor_zram():
    orig_size = read_sysfs("/sys/block/zram0/orig_data_size")
    comp_size = read_sysfs("/sys/block/zram0/compr_data_size")
    ratio = orig_size / comp_size
    
    if ratio < 2.0:
        log_warning("ZRAM compression ratio below 2:1")
        trigger_cache_reduction()
```

#### Memory Budget Enforcement

```
function enforce_memory_budget():
    current_usage = get_memory_usage()
    
    if current_usage > 5.5 * GB:
        // Soft limit - start eviction
        evict_response_cache(size=100 * MB)
        evict_attention_pages(num_pages=100)
    
    if current_usage > 5.8 * GB:
        // Hard limit - disable features
        disable_speculative_decoding()
        disable_precomputation()
        evict_response_cache(size=500 * MB)
    
    if current_usage > 6.0 * GB:
        // Critical - emergency measures
        log_error("Memory budget exceeded")
        force_garbage_collection()
        reject_new_queries()
```


### CPU Isolation and Real-Time Configuration

#### Kernel Boot Parameters

```bash
# /boot/cmdline.txt
isolcpus=2,3 nohz_full=2,3 rcu_nocbs=2,3 irqaffinity=0,1
```

**Explanation**:
- `isolcpus=2,3`: Isolate cores 2-3 from kernel scheduler
- `nohz_full=2,3`: Disable timer ticks on isolated cores
- `rcu_nocbs=2,3`: Move RCU callbacks off isolated cores
- `irqaffinity=0,1`: Route interrupts to cores 0-1

#### Process CPU Affinity

```cpp
void set_cpu_affinity(int core_id) {
    cpu_set_t cpuset;
    CPU_ZERO(&cpuset);
    CPU_SET(core_id, &cpuset);
    
    int result = sched_setaffinity(0, sizeof(cpuset), &cpuset);
    if (result != 0) {
        throw std::runtime_error("Failed to set CPU affinity");
    }
}

void set_realtime_priority(int priority) {
    struct sched_param param;
    param.sched_priority = priority;
    
    int result = sched_setscheduler(0, SCHED_FIFO, &param);
    if (result != 0) {
        throw std::runtime_error("Failed to set RT priority");
    }
}

// Usage
void initialize_llm_engine() {
    set_cpu_affinity(2);  // Bind to isolated core 2
    set_realtime_priority(60);
    // ... load models
}

void initialize_audio_pipeline() {
    set_cpu_affinity(3);  // Bind to isolated core 3
    set_realtime_priority(80);  // Higher priority than LLM
    // ... initialize audio
}
```

#### Latency Monitoring

```
function monitor_latency():
    // Track p50, p95, p99 latencies
    reflex_latencies = CircularBuffer(size=1000)
    router_latencies = CircularBuffer(size=1000)
    llm_ttft = CircularBuffer(size=100)
    
    while true:
        sleep(10)  // Check every 10 seconds
        
        reflex_p99 = percentile(reflex_latencies, 0.99)
        router_p99 = percentile(router_latencies, 0.99)
        
        if reflex_p99 > 15:  // ms
            log_warning("Reflex p99 latency exceeded: " + reflex_p99)
        
        if router_p99 > 250:  // ms
            log_warning("Router p99 latency exceeded: " + router_p99)
        
        avg_ttft = mean(llm_ttft)
        if avg_ttft > 1200:  // ms
            log_warning("LLM TTFT exceeded: " + avg_ttft)
```


### Telemetry System

#### Metrics Collection

```go
type TelemetryCollector struct {
    enabled bool
    metrics chan Metric
    writer  *MetricWriter
}

type Metric struct {
    Timestamp   time.Time
    Component   string
    MetricType  string
    Value       float64
    Labels      map[string]string
}

func (tc *TelemetryCollector) RecordLatency(component, stage string, latency time.Duration) {
    if !tc.enabled {
        return
    }
    
    tc.metrics <- Metric{
        Timestamp:  time.Now(),
        Component:  component,
        MetricType: "latency_ms",
        Value:      float64(latency.Milliseconds()),
        Labels:     map[string]string{"stage": stage},
    }
}

func (tc *TelemetryCollector) RecordMemory(component string, bytes int64) {
    if !tc.enabled {
        return
    }
    
    tc.metrics <- Metric{
        Timestamp:  time.Now(),
        Component:  component,
        MetricType: "memory_bytes",
        Value:      float64(bytes),
        Labels:     map[string]string{},
    }
}

func (tc *TelemetryCollector) RecordThroughput(component string, tokensPerSec float64) {
    if !tc.enabled {
        return
    }
    
    tc.metrics <- Metric{
        Timestamp:  time.Now(),
        Component:  component,
        MetricType: "throughput_tps",
        Value:      tokensPerSec,
        Labels:     map[string]string{},
    }
}
```

#### Environment Toggle

```go
func NewTelemetryCollector() *TelemetryCollector {
    enabled := true
    if os.Getenv("EDGEMIND_TELEMETRY") == "false" {
        enabled = false
        log.Info("Telemetry disabled via environment variable")
    }
    
    tc := &TelemetryCollector{
        enabled: enabled,
        metrics: make(chan Metric, 10000),
    }
    
    if enabled {
        tc.writer = NewMetricWriter("/var/log/edgemind/telemetry")
        go tc.processingLoop()
    }
    
    return tc
}
```

#### Metric Storage and Rotation

```go
func (tc *TelemetryCollector) processingLoop() {
    ticker := time.NewTicker(5 * time.Second)
    batch := make([]Metric, 0, 1000)
    
    for {
        select {
        case metric := <-tc.metrics:
            batch = append(batch, metric)
            
            if len(batch) >= 1000 {
                tc.writer.WriteBatch(batch)
                batch = batch[:0]
            }
        
        case <-ticker.C:
            if len(batch) > 0 {
                tc.writer.WriteBatch(batch)
                batch = batch[:0]
            }
            
            // Check file size and rotate if needed
            if tc.writer.Size() > 100*1024*1024 {  // 100MB
                tc.writer.Rotate()
            }
        }
    }
}

func (mw *MetricWriter) Rotate() {
    mw.file.Close()
    
    // Compress old file
    oldPath := mw.path + ".json"
    newPath := mw.path + "." + time.Now().Format("20060102-150405") + ".json.gz"
    compressFile(oldPath, newPath)
    
    // Open new file
    mw.file = os.Create(oldPath)
}
```


## Data Models

### Knowledge Graph Schema (SQLite)

```sql
-- Entities table
CREATE TABLE entities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type TEXT NOT NULL,  -- 'person', 'place', 'device', 'concept'
    name TEXT NOT NULL,
    embedding BLOB,  -- 768-dim float32 array
    created_at INTEGER NOT NULL,
    last_accessed INTEGER NOT NULL,
    access_count INTEGER DEFAULT 0,
    metadata TEXT  -- JSON blob for extensibility
);

CREATE INDEX idx_entities_name ON entities(name);
CREATE INDEX idx_entities_type ON entities(type);
CREATE INDEX idx_entities_last_accessed ON entities(last_accessed);

-- Edges table (relationships between entities)
CREATE TABLE edges (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    from_id INTEGER NOT NULL,
    to_id INTEGER NOT NULL,
    edge_type TEXT NOT NULL,  -- 'references', 'related_to', 'contains'
    weight REAL DEFAULT 0.5,
    last_updated INTEGER NOT NULL,
    access_count INTEGER DEFAULT 0,
    FOREIGN KEY (from_id) REFERENCES entities(id) ON DELETE CASCADE,
    FOREIGN KEY (to_id) REFERENCES entities(id) ON DELETE CASCADE
);

CREATE INDEX idx_edges_from ON edges(from_id);
CREATE INDEX idx_edges_to ON edges(to_id);
CREATE INDEX idx_edges_weight ON edges(weight DESC);

-- Conversations table
CREATE TABLE conversations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id TEXT NOT NULL,
    timestamp INTEGER NOT NULL,
    summary TEXT,
    summary_embedding BLOB  -- 768-dim float32 array
);

CREATE INDEX idx_conversations_user ON conversations(user_id);
CREATE INDEX idx_conversations_timestamp ON conversations(timestamp DESC);

-- Conversation entities junction table
CREATE TABLE conversation_entities (
    conversation_id INTEGER NOT NULL,
    entity_id INTEGER NOT NULL,
    weight REAL DEFAULT 1.0,
    PRIMARY KEY (conversation_id, entity_id),
    FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE CASCADE,
    FOREIGN KEY (entity_id) REFERENCES entities(id) ON DELETE CASCADE
);

-- Facts table (structured knowledge)
CREATE TABLE facts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    subject_id INTEGER NOT NULL,
    predicate TEXT NOT NULL,
    object_id INTEGER,
    object_literal TEXT,  -- For non-entity objects
    confidence REAL DEFAULT 1.0,
    source TEXT,  -- 'user', 'inferred', 'external'
    created_at INTEGER NOT NULL,
    FOREIGN KEY (subject_id) REFERENCES entities(id) ON DELETE CASCADE,
    FOREIGN KEY (object_id) REFERENCES entities(id) ON DELETE CASCADE
);

CREATE INDEX idx_facts_subject ON facts(subject_id);
CREATE INDEX idx_facts_predicate ON facts(predicate);

-- Query patterns table (for pre-computation)
CREATE TABLE query_patterns (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    intent TEXT NOT NULL,
    next_intent TEXT NOT NULL,
    count INTEGER DEFAULT 1,
    probability REAL,
    last_seen INTEGER NOT NULL
);

CREATE UNIQUE INDEX idx_patterns_transition ON query_patterns(intent, next_intent);
```

### Configuration Schema (YAML)

```yaml
# config.yaml
system:
  memory_limit_gb: 6.0
  cpu_isolation:
    enabled: true
    llm_core: 2
    audio_core: 3
  zram:
    enabled: true
    size_gb: 2.0
    algorithm: lz4

models:
  llm:
    path: /opt/edgemind/models/llama-3-8b-q4.gguf
    quantization: q4_0
    context_length: 4096
    batch_size: 512
  draft:
    path: /opt/edgemind/models/llama-160m-q8.gguf
    quantization: q8_0
  distilbert:
    path: /opt/edgemind/models/distilbert-base
    quantization: int8
  fasttext:
    path: /opt/edgemind/models/fasttext-commands.bin
  whisper:
    path: /opt/edgemind/models/whisper-small
  piper:
    path: /opt/edgemind/models/piper-en-us

pipeline:
  reflex:
    confidence_threshold: 0.95
    timeout_ms: 10
  router:
    timeout_ms: 200
    embedding_dim: 768
  llm:
    ttft_target_ms: 1200
    throughput_target_tps: 5.0
    speculative_decoding:
      enabled: true
      draft_tokens: 4

graph_rag:
  database_path: /var/lib/edgemind/knowledge.db
  edge_weight:
    recency_weight: 0.3
    frequency_weight: 0.2
    relevance_weight: 0.5
    recency_halflife_days: 7.0
  retrieval:
    max_nodes: 10
    weight_threshold: 0.3
    max_depth: 3
  pruning:
    max_nodes: 10000
    min_weight_threshold: 0.2

precomputation:
  enabled: true
  probability_threshold: 0.7
  idle_cpu_threshold: 0.8
  idle_duration_seconds: 2.0
  cache_ttl_seconds: 300

mqtt:
  enabled: true
  port: 1883
  auth:
    enabled: true
    username: edgemind
    password_file: /etc/edgemind/mqtt_password
  qos: 1

telemetry:
  enabled: true
  log_path: /var/log/edgemind/telemetry
  max_file_size_mb: 100
  collection_interval_seconds: 5

audio:
  sample_rate: 16000
  channels: 1
  chunk_size: 1024
  vad_threshold: 0.5
  echo_cancellation: true
```

### In-Memory Data Structures

#### Slot-Based Batch Scheduler

```cpp
struct Slot {
    int id;
    bool active;
    std::vector<int> token_ids;
    std::vector<Page*> kv_pages;
    int num_tokens_generated;
    int max_tokens;
    float* logits_buffer;
};

class BatchScheduler {
public:
    static constexpr int MAX_SLOTS = 4;
    
    std::optional<int> allocate_slot();
    void free_slot(int slot_id);
    std::vector<int> get_active_slots();
    bool has_available_slot();
    
private:
    std::array<Slot, MAX_SLOTS> slots_;
    std::mutex mutex_;
};
```

#### Response Cache

```go
type ResponseCache struct {
    cache map[string]CachedResponse
    lru   *list.List
    mutex sync.RWMutex
    maxSize int64
    currentSize int64
}

type CachedResponse struct {
    Query      string
    Response   string
    Embedding  []float32
    Timestamp  time.Time
    TTL        time.Duration
    Size       int64
}

func (rc *ResponseCache) Get(query string, queryEmbedding []float32) (string, bool) {
    rc.mutex.RLock()
    defer rc.mutex.RUnlock()
    
    // Exact match
    if cached, ok := rc.cache[query]; ok {
        if time.Since(cached.Timestamp) < cached.TTL {
            return cached.Response, true
        }
    }
    
    // Semantic match (cosine similarity > 0.95)
    for _, cached := range rc.cache {
        if time.Since(cached.Timestamp) >= cached.TTL {
            continue
        }
        
        similarity := cosineSimilarity(queryEmbedding, cached.Embedding)
        if similarity > 0.95 {
            return cached.Response, true
        }
    }
    
    return "", false
}
```


## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Pipeline Stage Latency Properties

Property 1: Reflex stage latency bound
*For any* user query, when processed by the Reflex_Stage, classification SHALL complete within 10 milliseconds
**Validates: Requirements 1.1**

Property 2: Reflex stage p99 latency bound
*For any* set of 1000 user queries, when processed by the Reflex_Stage, the 99th percentile latency SHALL be within 15 milliseconds
**Validates: Requirements 7.4**

Property 3: Router stage latency bound
*For any* user query that passes to the Router_Stage, classification SHALL complete within 200 milliseconds
**Validates: Requirements 1.3**

Property 4: Router stage p99 latency bound
*For any* set of 1000 user queries processed by the Router_Stage, the 99th percentile latency SHALL be within 250 milliseconds
**Validates: Requirements 7.5**

Property 5: LLM TTFT bound
*For any* prompt sent to the LLM_Engine, the time to first token SHALL be under 1.2 seconds
**Validates: Requirements 1.5**

Property 6: LLM throughput bound
*For any* single query generation, the LLM_Engine SHALL maintain throughput above 5 tokens per second
**Validates: Requirements 1.6**

Property 7: Reflex end-to-end latency
*For any* strict command query, the complete pipeline from input to response SHALL complete within 500 milliseconds
**Validates: Requirements 1.7**

### Pipeline Control Flow Properties

Property 8: Reflex early exit
*For any* query where Reflex_Stage confidence exceeds 0.95, the Router_Stage and Reasoning_Stage SHALL NOT be invoked
**Validates: Requirements 1.2**

Property 9: Router to handler routing
*For any* query processed by Router_Stage, the determined intent SHALL result in invocation of the corresponding handler or Reasoning_Stage
**Validates: Requirements 1.4**

Property 10: Audio to reflex flow
*For any* transcribed audio text, the Audio_Pipeline SHALL pass the text to Reflex_Stage
**Validates: Requirements 9.5**

### Speculative Decoding Properties

Property 11: Draft model invocation
*For any* LLM generation request, the Draft_Model SHALL be invoked to predict candidate tokens
**Validates: Requirements 2.1**

Property 12: Prediction verification correctness
*For any* set of draft predictions, only tokens that match the LLM verification SHALL be accepted in the output
**Validates: Requirements 2.3**

Property 13: Speculative decoding speedup
*For any* prompt, when speculative decoding is enabled, generation time SHALL be at most 67% of autoregressive decoding time (1.5x speedup)
**Validates: Requirements 2.4**

Property 14: Speculative decoding memory adaptation
*For any* system state where memory usage exceeds 5.5GB, speculative decoding SHALL be disabled
**Validates: Requirements 2.5**

### Graph-RAG Properties

Property 15: Entity resolution invocation
*For any* query containing named entities, the Graph_RAG SHALL invoke entity resolution using the Knowledge_Graph
**Validates: Requirements 3.1**

Property 16: Edge weight composition
*For any* edge in the Knowledge_Graph, the computed weight SHALL incorporate recency, frequency, and semantic relevance components
**Validates: Requirements 3.2**

Property 17: Recency exponential decay
*For any* edge, the recency component of its weight SHALL follow exponential decay with half-life of 7 days
**Validates: Requirements 3.3**

Property 18: Frequency normalization
*For any* edge, the frequency component SHALL be normalized by the average frequency of the target entity's type
**Validates: Requirements 3.4**

Property 19: Semantic relevance from embeddings
*For any* edge, the relevance component SHALL be computed as cosine similarity between query embedding and target entity embedding
**Validates: Requirements 3.5**

Property 20: Context retrieval threshold
*For any* context retrieval operation, all returned nodes SHALL have combined weight above 0.3
**Validates: Requirements 3.6**

Property 21: Graph persistence latency
*For any* Knowledge_Graph update, changes SHALL be persisted to local storage within 100 milliseconds
**Validates: Requirements 3.7**

### Predictive Pre-Computation Properties

Property 22: High-probability sequence identification
*For any* identified query sequence, its transition probability SHALL be above 0.7 (70%)
**Validates: Requirements 4.1**

Property 23: Idle-time pre-computation trigger
*For any* high-probability sequence, pre-computation SHALL be triggered during idle periods (CPU < 80% for 2+ seconds)
**Validates: Requirements 4.2**

Property 24: Pre-computed response latency
*For any* query with a pre-computed response available, serving latency SHALL be under 50 milliseconds
**Validates: Requirements 4.4**

Property 25: Pre-computation LRU eviction
*For any* memory state exceeding 5GB, the least-recently-used pre-computed responses SHALL be evicted first
**Validates: Requirements 4.5**

Property 26: Pre-computation CPU adaptation
*For any* system state where CPU utilization exceeds 80%, pre-computation tasks SHALL be paused
**Validates: Requirements 4.6**

### Entity Resolution Properties

Property 27: Entity extraction invocation
*For any* query containing named entities, the EdgeMind_System SHALL extract entities using DistilBERT_Model
**Validates: Requirements 5.1**

Property 28: Fuzzy matching for resolution
*For any* extracted entity, resolution SHALL use fuzzy matching against existing Knowledge_Graph nodes
**Validates: Requirements 5.2**

Property 29: Context-based disambiguation
*For any* entity with multiple fuzzy match candidates, disambiguation SHALL use context embedding similarity
**Validates: Requirements 5.3**

Property 30: Low-confidence entity creation
*For any* entity disambiguation with confidence below 0.7, a new entity node SHALL be created
**Validates: Requirements 5.4**

Property 31: Initial edge weight
*For any* newly created entity node, edges to related entities SHALL have initial weight of 0.5
**Validates: Requirements 5.5**

Property 32: Edge weight increment
*For any* entity reference, the corresponding edge weight SHALL increment by 0.1, capped at maximum of 1.0
**Validates: Requirements 5.6**

Property 33: Graph pruning
*For any* Knowledge_Graph state exceeding 10000 nodes, nodes with total edge weight below 0.2 SHALL be pruned
**Validates: Requirements 5.7**

### Memory Management Properties

Property 34: Memory hard limit invariant
*For any* system state during execution, total memory usage SHALL remain below 6GB
**Validates: Requirements 6.1**

Property 35: Soft limit cleanup trigger
*For any* system state where memory usage exceeds 5.5GB, garbage collection and cache eviction SHALL be triggered
**Validates: Requirements 6.2**

Property 36: Hard limit feature disabling
*For any* system state where memory usage exceeds 5.8GB, speculative decoding and pre-computation SHALL be disabled
**Validates: Requirements 6.3**

Property 37: Paged attention block size
*For any* memory allocation by paged attention, the allocation SHALL be in 256KB blocks
**Validates: Requirements 6.4**

Property 38: Page deallocation latency
*For any* page block freed by the LLM_Engine, it SHALL be returned to the page pool within 10 milliseconds
**Validates: Requirements 6.5**

Property 39: ZRAM compression monitoring
*For any* system state where ZRAM compression ratio falls below 2:1, a warning SHALL be logged and cache sizes SHALL be reduced
**Validates: Requirements 6.7**

### Telemetry Properties

Property 40: Comprehensive telemetry collection
*For any* system execution with telemetry enabled, metrics SHALL be collected for: pipeline stage latencies, memory usage (every 5 seconds), token throughput, Graph-RAG performance, and speculative decoding acceptance rates
**Validates: Requirements 8.1, 8.2, 8.3, 8.4, 8.5**

Property 41: Telemetry environment toggle
*For any* system execution where EDGEMIND_TELEMETRY environment variable is set to "false", no telemetry metrics SHALL be collected
**Validates: Requirements 8.6**

Property 42: Telemetry JSON format
*For any* telemetry data written to storage, the output SHALL be valid JSON format
**Validates: Requirements 8.7**

Property 43: Telemetry file rotation
*For any* telemetry file exceeding 100MB, the file SHALL be rotated and old data SHALL be compressed
**Validates: Requirements 8.8**

### Audio Processing Properties

Property 44: VAD accuracy
*For any* labeled audio test set, voice activity detection accuracy SHALL be at least 95%
**Validates: Requirements 9.3**

Property 45: Transcription latency
*For any* audio segment with detected voice activity, transcription SHALL complete within 300 milliseconds
**Validates: Requirements 9.4**

Property 46: Speech synthesis latency
*For any* text input to TTS, audio synthesis SHALL complete within 200 milliseconds
**Validates: Requirements 9.6**

### IoT Control Properties

Property 47: MQTT authentication enforcement
*For any* IoT device connection attempt without valid credentials, the MQTT_Broker SHALL reject the connection
**Validates: Requirements 10.2**

Property 48: Device control message publishing
*For any* user device control request, an MQTT message SHALL be published to the corresponding device topic
**Validates: Requirements 10.3**

Property 49: Device state graph updates
*For any* device state change message received, the Knowledge_Graph SHALL be updated with the new state
**Validates: Requirements 10.4**

Property 50: MQTT QoS level
*For any* MQTT message published by EdgeMind_System, the QoS level SHALL be 1
**Validates: Requirements 10.5**

Property 51: MQTT retry on unavailability
*For any* MQTT message when broker is unavailable, the message SHALL be queued and retry SHALL occur every 5 seconds
**Validates: Requirements 10.6**

Property 52: Offline IoT operation
*For any* IoT control function, the system SHALL operate without internet connectivity
**Validates: Requirements 10.7**

### Continuous Batching Properties

Property 53: Query batching
*For any* set of concurrent queries, the LLM_Engine SHALL batch them using slot-based scheduling
**Validates: Requirements 11.1**

Property 54: Unique slot assignment
*For any* query allocated a slot, it SHALL receive a unique KV cache slot not assigned to other active queries
**Validates: Requirements 11.2**

Property 55: FIFO queueing when full
*For any* sequence of queries arriving when all slots are full, they SHALL be processed in FIFO order
**Validates: Requirements 11.3**

Property 56: Slot recycling latency
*For any* completed query, its slot SHALL be freed and assigned to the next queued query within 5 milliseconds
**Validates: Requirements 11.4**

Property 57: Batched throughput
*For any* query in a batch, per-query throughput SHALL remain above 4 tokens per second
**Validates: Requirements 11.5**

Property 58: Batch size limit
*For any* system state with 4 active concurrent queries, the 5th concurrent query SHALL be rejected with backpressure signal
**Validates: Requirements 11.6**

Property 59: Attention mask padding
*For any* batch with queries of different context lengths, attention masks SHALL be padded to the maximum length in the batch
**Validates: Requirements 11.7**

### Model Quality Properties

Property 60: Checksum verification
*For any* quantized model file with corrupted checksum, the loading operation SHALL fail with an error
**Validates: Requirements 12.4**

Property 61: Quantization quality preservation
*For any* test set, quantized model perplexity SHALL be within 5% of full-precision baseline perplexity
**Validates: Requirements 12.5**

### Error Handling Properties

Property 62: Allocation failure recovery
*For any* memory allocation failure, the system SHALL log the error and attempt cache eviction
**Validates: Requirements 13.1**

Property 63: Feature disabling on eviction failure
*For any* cache eviction that fails to free sufficient memory, non-essential features SHALL be disabled
**Validates: Requirements 13.2**

Property 64: LLM crash recovery
*For any* LLM_Engine crash, the system SHALL restart it within 5 seconds
**Validates: Requirements 13.3**

Property 65: Model loading retry
*For any* model loading failure, the system SHALL retry up to 3 times with exponential backoff
**Validates: Requirements 13.4**

Property 66: Graph corruption recovery
*For any* Knowledge_Graph corruption detection, the system SHALL restore from the last valid backup
**Validates: Requirements 13.5**

Property 67: Audio device graceful degradation
*For any* system state where audio input device is unavailable, the system SHALL continue operating with text-only interface
**Validates: Requirements 13.6**

Property 68: Thermal throttling
*For any* system state where CPU temperature exceeds 80°C, inference SHALL be throttled to reduce load
**Validates: Requirements 13.7**

### Configuration Properties

Property 69: Default configuration generation
*For any* system startup with missing configuration file, a default configuration SHALL be created with all documented parameters
**Validates: Requirements 14.2**

Property 70: Configuration validation
*For any* configuration loaded, all parameters SHALL be validated against defined schemas
**Validates: Requirements 14.3**

Property 71: Invalid parameter fallback
*For any* configuration with invalid parameters, errors SHALL be logged and default values SHALL be used for invalid parameters
**Validates: Requirements 14.4**

Property 72: Hot configuration reload
*For any* runtime configuration update via SIGHUP, parameters SHALL be reloaded without process restart
**Validates: Requirements 14.6**


## Error Handling

### Error Categories and Recovery Strategies

#### 1. Resource Exhaustion Errors

**Memory Exhaustion**:
```
Error: Memory allocation failed
Recovery Strategy:
  1. Log error with current memory usage
  2. Trigger immediate garbage collection
  3. Evict response cache (up to 500MB)
  4. Evict LRU attention pages (up to 200 pages)
  5. If still insufficient, disable speculative decoding
  6. If still insufficient, disable pre-computation
  7. If still insufficient, reject new queries with 503 error
```

**Slot Exhaustion**:
```
Error: All KV cache slots occupied
Recovery Strategy:
  1. Queue incoming query with FIFO ordering
  2. Return backpressure signal to client
  3. Monitor queue depth
  4. If queue exceeds 10 queries, reject with 429 error
```

**Disk Space Exhaustion**:
```
Error: Insufficient disk space for telemetry/graph
Recovery Strategy:
  1. Rotate and compress telemetry files immediately
  2. Prune Knowledge_Graph aggressively (threshold 0.3 instead of 0.2)
  3. If still insufficient, disable telemetry
  4. Log critical error for operator intervention
```

#### 2. Model Loading and Inference Errors

**Model Loading Failure**:
```
Error: Failed to load model file
Recovery Strategy:
  1. Log error with file path and error details
  2. Wait 1 second (exponential backoff: 1s, 2s, 4s)
  3. Retry loading (up to 3 attempts)
  4. If all retries fail, exit with fatal error
  5. Operator must fix model files and restart
```

**Checksum Mismatch**:
```
Error: Model file checksum verification failed
Recovery Strategy:
  1. Log error with expected and actual checksums
  2. Do NOT retry (corrupted file)
  3. Exit with fatal error
  4. Operator must replace corrupted model file
```

**Inference Timeout**:
```
Error: LLM generation exceeded timeout (30 seconds)
Recovery Strategy:
  1. Log warning with prompt and timeout duration
  2. Terminate generation gracefully
  3. Free slot and return partial response
  4. If timeouts exceed 10% of requests, log critical alert
```

#### 3. Component Crash and Recovery

**LLM Engine Crash**:
```
Error: LLM process terminated unexpectedly
Recovery Strategy:
  1. Log crash with exit code and signal
  2. Capture core dump if available
  3. Wait 1 second
  4. Restart LLM engine process
  5. Reload models
  6. If restart completes within 5 seconds, resume operation
  7. If crash occurs 3 times within 60 seconds, exit with fatal error
```

**Audio Pipeline Crash**:
```
Error: Audio process terminated unexpectedly
Recovery Strategy:
  1. Log crash details
  2. Attempt restart within 2 seconds
  3. If restart fails, continue with text-only mode
  4. Log warning that audio is unavailable
  5. Periodically retry audio initialization (every 60 seconds)
```

**MQTT Broker Crash**:
```
Error: MQTT broker process terminated
Recovery Strategy:
  1. Log crash details
  2. Queue all outgoing IoT messages
  3. Restart broker within 3 seconds
  4. Replay queued messages
  5. If restart fails, continue without IoT control
  6. Log critical error for operator intervention
```

#### 4. Data Corruption Errors

**Knowledge Graph Corruption**:
```
Error: SQLite database integrity check failed
Recovery Strategy:
  1. Log error with corruption details
  2. Close database connection
  3. Locate most recent backup (hourly backups retained for 7 days)
  4. Restore from backup
  5. If restoration succeeds, resume operation
  6. If no valid backup exists, initialize empty graph
  7. Log data loss incident
```

**Configuration Corruption**:
```
Error: YAML configuration parsing failed
Recovery Strategy:
  1. Log error with parsing details
  2. Attempt to load backup configuration
  3. If backup fails, generate default configuration
  4. Log warning about using defaults
  5. Continue operation with default/backup config
```

#### 5. Hardware and System Errors

**Thermal Throttling**:
```
Error: CPU temperature exceeds 80°C
Recovery Strategy:
  1. Log temperature reading
  2. Reduce LLM batch size from 4 to 2
  3. Increase generation delay by 50ms between tokens
  4. Disable pre-computation
  5. Monitor temperature every 10 seconds
  6. If temperature drops below 75°C, gradually restore normal operation
  7. If temperature exceeds 85°C, pause all inference for 30 seconds
```

**Audio Device Unavailable**:
```
Error: Cannot open audio input device
Recovery Strategy:
  1. Log error with device details
  2. Continue operation in text-only mode
  3. Retry device initialization every 60 seconds
  4. If device becomes available, resume audio processing
  5. No user-visible error (graceful degradation)
```

**CPU Isolation Failure**:
```
Error: Cannot set CPU affinity (insufficient permissions)
Recovery Strategy:
  1. Log warning about missing CPU isolation
  2. Continue operation without isolation
  3. Latency targets may not be met
  4. Recommend operator fix permissions and restart
```

### Error Logging Format

All errors are logged in structured JSON format:

```json
{
  "timestamp": "2024-01-15T10:30:45.123Z",
  "level": "ERROR",
  "component": "LLMEngine",
  "error_type": "MemoryAllocationFailure",
  "message": "Failed to allocate 256KB page block",
  "context": {
    "current_memory_gb": 5.9,
    "requested_bytes": 262144,
    "active_slots": 3,
    "available_pages": 0
  },
  "recovery_action": "evict_cache",
  "recovery_success": true
}
```

### Circuit Breaker Pattern

For external dependencies (MQTT broker, audio devices), implement circuit breaker:

```
States: CLOSED, OPEN, HALF_OPEN

CLOSED (normal operation):
  - Allow all operations
  - Track failure rate
  - If failures exceed 50% over 10 attempts, transition to OPEN

OPEN (failing fast):
  - Reject all operations immediately
  - After 30 seconds, transition to HALF_OPEN

HALF_OPEN (testing recovery):
  - Allow 3 test operations
  - If all succeed, transition to CLOSED
  - If any fail, transition back to OPEN
```


## Testing Strategy

### Dual Testing Approach

EdgeMind requires both unit tests and property-based tests for comprehensive coverage:

- **Unit tests**: Verify specific examples, edge cases, error conditions, and integration points
- **Property-based tests**: Verify universal properties across all inputs through randomization

Together, these approaches provide comprehensive coverage where unit tests catch concrete bugs and property tests verify general correctness.

### Property-Based Testing Framework

**Language-Specific Libraries**:
- **C++**: RapidCheck for LLM engine and paged attention components
- **Go**: gopter for orchestrator and telemetry components  
- **Python**: Hypothesis for audio pipeline and classification components

**Configuration**:
- Minimum 100 iterations per property test (due to randomization)
- Each property test must reference its design document property
- Tag format: `Feature: edgemind-embedded-assistant, Property {number}: {property_text}`

**Example Property Test Structure** (Python/Hypothesis):

```python
from hypothesis import given, strategies as st
import pytest

# Feature: edgemind-embedded-assistant, Property 1: Reflex stage latency bound
@given(query=st.text(min_size=1, max_size=500))
def test_reflex_latency_bound(query):
    """For any user query, reflex classification completes within 10ms"""
    start = time.perf_counter()
    result = reflex_classifier.classify(query)
    elapsed_ms = (time.perf_counter() - start) * 1000
    
    assert elapsed_ms < 10.0, f"Reflex latency {elapsed_ms}ms exceeded 10ms"
    assert result.confidence >= 0.0 and result.confidence <= 1.0
```

**Example Property Test Structure** (Go/gopter):

```go
// Feature: edgemind-embedded-assistant, Property 34: Memory hard limit invariant
func TestMemoryHardLimitInvariant(t *testing.T) {
    properties := gopter.NewProperties(nil)
    
    properties.Property("memory usage never exceeds 6GB", prop.ForAll(
        func(queries []string) bool {
            orchestrator := NewOrchestrator()
            defer orchestrator.Shutdown()
            
            for _, query := range queries {
                orchestrator.ProcessQuery(query)
                memUsage := getMemoryUsageGB()
                if memUsage > 6.0 {
                    return false
                }
            }
            return true
        },
        gen.SliceOf(gen.AnyString()),
    ))
    
    properties.TestingRun(t, gopter.ConsoleReporter(false))
}
```

**Example Property Test Structure** (C++/RapidCheck):

```cpp
// Feature: edgemind-embedded-assistant, Property 37: Paged attention block size
TEST_CASE("Paged attention allocates in 256KB blocks") {
    rc::check("all allocations are 256KB blocks", [](int num_pages) {
        RC_PRE(num_pages > 0 && num_pages < 1000);
        
        PagedAttentionManager manager;
        auto pages = manager.allocate_pages(num_pages);
        
        for (const auto& page : pages) {
            RC_ASSERT(page->size == 256 * 1024);
        }
        
        manager.free_pages(pages);
    });
}
```

### Unit Testing Strategy

**Focus Areas for Unit Tests**:

1. **Specific Examples**:
   - Known command patterns for reflex classifier
   - Sample queries with expected intents for router
   - Example entity resolution scenarios

2. **Edge Cases**:
   - Empty queries
   - Extremely long queries (>4096 tokens)
   - Queries with special characters and Unicode
   - Concurrent query limits (exactly 4 slots)
   - Memory exactly at thresholds (5.5GB, 5.8GB, 6.0GB)

3. **Error Conditions**:
   - Model file not found
   - Corrupted model checksums
   - Database connection failures
   - MQTT broker unavailable
   - Audio device missing

4. **Integration Points**:
   - Pipeline stage transitions (reflex → router → LLM)
   - Graph-RAG context injection into LLM prompts
   - MQTT message publishing on IoT commands
   - Telemetry collection across components

**Example Unit Test**:

```python
def test_reflex_classifier_known_commands():
    """Test reflex classifier on known strict commands"""
    classifier = ReflexClassifier()
    
    # Positive examples
    assert classifier.classify("turn on the lights").intent == "lights_on"
    assert classifier.classify("set timer for 5 minutes").intent == "timer_set"
    assert classifier.classify("what time is it").intent == "time_query"
    
    # Negative examples (should pass to router)
    result = classifier.classify("what's the weather like tomorrow")
    assert result.confidence < 0.95  # Below threshold

def test_memory_threshold_triggers():
    """Test that memory thresholds trigger correct actions"""
    system = EdgeMindSystem()
    
    # Simulate memory at 5.5GB
    system.set_memory_usage(5.5 * GB)
    assert system.garbage_collection_triggered
    assert system.cache_eviction_triggered
    
    # Simulate memory at 5.8GB
    system.set_memory_usage(5.8 * GB)
    assert not system.speculative_decoding_enabled
    assert not system.precomputation_enabled
    
    # Simulate memory at 6.0GB
    system.set_memory_usage(6.0 * GB)
    assert system.rejecting_new_queries

def test_entity_resolution_disambiguation():
    """Test entity resolution with ambiguous matches"""
    kg = KnowledgeGraph()
    kg.add_entity("Paris", type="city", country="France")
    kg.add_entity("Paris", type="person", context="Greek mythology")
    
    # Context should disambiguate
    query = "What's the weather in Paris?"
    context_embedding = get_embedding(query)
    entity = kg.resolve_entity("Paris", context_embedding)
    
    assert entity.type == "city"
    assert entity.country == "France"
```

### Integration Testing

**End-to-End Scenarios**:

1. **Voice Query Flow**:
   - Audio input → VAD → Whisper → Reflex → Response → Piper → Audio output
   - Verify latency targets met
   - Verify echo cancellation active

2. **IoT Control Flow**:
   - Voice command → Intent classification → MQTT publish → Device state update → Graph update
   - Verify offline operation
   - Verify QoS level 1

3. **Pre-Computation Flow**:
   - Query sequence → Pattern analysis → Idle detection → Pre-computation → Cache hit
   - Verify <50ms cache hit latency
   - Verify LRU eviction under memory pressure

4. **Error Recovery Flow**:
   - LLM crash → Detection → Restart → Model reload → Resume operation
   - Verify <5 second recovery time

### Performance Testing

**Latency Benchmarks**:
```bash
# Run 1000 queries and measure p50, p95, p99
./benchmark_latency --queries 1000 --stage reflex
./benchmark_latency --queries 1000 --stage router
./benchmark_latency --queries 100 --stage llm
```

**Throughput Benchmarks**:
```bash
# Measure tokens/sec with different batch sizes
./benchmark_throughput --batch-size 1
./benchmark_throughput --batch-size 2
./benchmark_throughput --batch-size 4
```

**Memory Profiling**:
```bash
# Monitor memory usage over 1 hour of operation
./profile_memory --duration 3600 --query-rate 10
```

**Stress Testing**:
```bash
# Test system under sustained load
./stress_test --concurrent-queries 4 --duration 600 --memory-limit 6GB
```

### Test Data Generation

**Synthetic Query Generation**:
- Use GPT-4 to generate diverse query sets
- Categories: strict commands, ambiguous queries, open-ended questions
- Include edge cases: empty, very long, special characters

**Audio Test Data**:
- LibriSpeech dataset for transcription accuracy
- Synthetic noise for VAD testing
- Echo simulation for AEC testing

**Knowledge Graph Test Data**:
- Generate synthetic entity graphs with known structure
- Vary graph sizes: 100, 1000, 10000 nodes
- Test traversal performance and correctness

### Continuous Testing

**Pre-Commit Hooks**:
- Run unit tests (<5 minutes)
- Run fast property tests (100 iterations, <10 minutes)

**CI Pipeline**:
- Full unit test suite
- Full property test suite (1000 iterations)
- Integration tests
- Performance regression tests
- Memory leak detection (Valgrind for C++)

**Nightly Tests**:
- Extended property tests (10000 iterations)
- Stress tests (24 hour duration)
- Full system profiling

### Test Coverage Goals

- **Unit test coverage**: >80% line coverage for all components
- **Property test coverage**: 100% of correctness properties implemented
- **Integration test coverage**: All major user flows covered
- **Performance test coverage**: All latency and throughput targets validated

