# Telemetry Package

The telemetry package provides comprehensive performance monitoring and metrics collection for the EdgeMind system.

## Features

- **Channel-based metrics collection**: Non-blocking metric recording with buffered channels
- **Environment variable toggle**: Enable/disable telemetry via `EDGEMIND_TELEMETRY` environment variable
- **Metric batching**: Efficient batch processing of metrics (1000 metrics per batch)
- **Periodic flushing**: Automatic flush every 5 seconds per requirements
- **File rotation**: Automatic rotation when files exceed 100MB
- **Compression**: Automatic gzip compression of rotated files
- **JSON format**: All metrics stored in JSON format for easy parsing

## Usage

### Creating a Telemetry Collector

```go
import "github.com/edgemind/go/internal/telemetry"

// Create collector (enabled by default)
tc, err := telemetry.NewTelemetryCollector("/var/log/edgemind/telemetry")
if err != nil {
    log.Fatal(err)
}
defer tc.Shutdown()
```

### Recording Metrics

```go
// Record latency (automatically converted to milliseconds)
tc.RecordLatency("reflex", "classification", 8*time.Millisecond)

// Record memory usage (in bytes)
tc.RecordMemory("llm_engine", 4500*1024*1024)

// Record throughput (tokens per second)
tc.RecordThroughput("llm_engine", 5.2)

// Record counter with labels
labels := map[string]string{"status": "success"}
tc.RecordCounter("graph_rag", "queries", 1, labels)

// Record gauge with labels
tc.RecordGauge("orchestrator", "active_queries", 3, nil)
```

### Disabling Telemetry

Set the environment variable before starting the application:

```bash
export EDGEMIND_TELEMETRY=false
./orchestrator
```

Or in code:

```go
os.Setenv("EDGEMIND_TELEMETRY", "false")
tc, _ := telemetry.NewTelemetryCollector("/var/log/edgemind/telemetry")
// No metrics will be collected
```

### Graceful Shutdown

```go
// Flushes remaining metrics and closes files
if err := tc.Shutdown(); err != nil {
    log.Printf("Error shutting down telemetry: %v", err)
}
```

## Metric Types

### MetricTypeLatency
Records latency measurements in milliseconds. Used for pipeline stage latencies.

**Example:**
```json
{
  "timestamp": "2024-01-15T10:30:45.123Z",
  "component": "reflex",
  "metric_type": "latency_ms",
  "value": 8.5,
  "labels": {"stage": "classification"}
}
```

### MetricTypeMemory
Records memory usage in bytes. Used for component memory tracking.

**Example:**
```json
{
  "timestamp": "2024-01-15T10:30:45.123Z",
  "component": "llm_engine",
  "metric_type": "memory_bytes",
  "value": 4500000000,
  "labels": {}
}
```

### MetricTypeThroughput
Records throughput in tokens per second. Used for LLM generation performance.

**Example:**
```json
{
  "timestamp": "2024-01-15T10:30:45.123Z",
  "component": "llm_engine",
  "metric_type": "throughput_tps",
  "value": 5.2,
  "labels": {}
}
```

### MetricTypeCounter
Records counter values. Used for event counting.

**Example:**
```json
{
  "timestamp": "2024-01-15T10:30:45.123Z",
  "component": "graph_rag",
  "metric_type": "counter",
  "value": 1,
  "labels": {"name": "queries", "status": "success"}
}
```

### MetricTypeGauge
Records gauge values. Used for current state measurements.

**Example:**
```json
{
  "timestamp": "2024-01-15T10:30:45.123Z",
  "component": "orchestrator",
  "metric_type": "gauge",
  "value": 3,
  "labels": {"name": "active_queries"}
}
```

## File Management

### File Structure

```
/var/log/edgemind/
├── telemetry.json              # Current active file
├── telemetry.20240115-103045.json.gz  # Rotated and compressed
└── telemetry.20240115-093022.json.gz  # Older rotated file
```

### Rotation

Files are automatically rotated when they exceed 100MB. The rotation process:

1. Closes the current file
2. Renames it with a timestamp: `telemetry.YYYYMMDD-HHMMSS.json`
3. Compresses it in the background: `telemetry.YYYYMMDD-HHMMSS.json.gz`
4. Opens a new `telemetry.json` file

### Compression

Rotated files are automatically compressed using gzip in a background goroutine. The original uncompressed file is removed after successful compression.

## Performance Characteristics

- **Channel buffer**: 10,000 metrics
- **Batch size**: 1,000 metrics
- **Flush interval**: 5 seconds
- **File rotation**: 100MB threshold
- **Non-blocking**: Metrics are dropped if channel is full (prevents blocking)

## Requirements Validation

This implementation satisfies the following requirements:

- **8.1**: Collects latency metrics for each pipeline stage
- **8.2**: Collects memory usage metrics every 5 seconds
- **8.3**: Collects token generation throughput metrics
- **8.4**: Collects Graph-RAG query performance metrics
- **8.5**: Collects speculative decoding acceptance rates
- **8.6**: Respects EDGEMIND_TELEMETRY environment variable
- **8.7**: Writes metrics in JSON format
- **8.8**: Rotates and compresses files exceeding 100MB

## Testing

Run tests:

```bash
cd go/internal/telemetry
go test -v
```

Run tests with coverage:

```bash
go test -v -cover
```

## Thread Safety

All public methods are thread-safe and can be called concurrently from multiple goroutines. The collector uses:

- Buffered channels for metric queuing
- Mutex locks for writer operations
- Atomic operations where appropriate
