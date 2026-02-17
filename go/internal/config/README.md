# Configuration Package

This package provides YAML configuration management for the EdgeMind embedded AI assistant system.

## Features

- **Complete Configuration Schema**: Defines all system parameters with proper types
- **YAML Loading and Parsing**: Reads configuration from YAML files
- **Validation**: Validates all parameters against defined schemas
- **Default Generation**: Creates default configuration with documented parameters
- **Automatic Fallback**: Uses defaults for invalid parameters with logging

## Usage

### Load Configuration

```go
import "github.com/edgemind/embedded-assistant/internal/config"

// Load configuration from file
cfg, err := config.Load("/etc/edgemind/config.yaml")
if err != nil {
    log.Fatalf("Failed to load config: %v", err)
}
```

### Load or Create Default

```go
// Load configuration, or create default if missing
cfg, err := config.LoadOrDefault("/etc/edgemind/config.yaml")
if err != nil {
    log.Fatalf("Failed to load config: %v", err)
}
```

### Create Default Configuration

```go
// Get default configuration
cfg := config.Default()

// Save to file
if err := cfg.Save("/etc/edgemind/config.yaml"); err != nil {
    log.Fatalf("Failed to save config: %v", err)
}
```

### Validate Configuration

```go
// Validate configuration
if err := cfg.Validate(); err != nil {
    log.Fatalf("Invalid configuration: %v", err)
}
```

### Validate with Automatic Defaults

```go
// Validate and apply defaults for invalid parameters
if err := cfg.ValidateOrDefault(); err != nil {
    log.Fatalf("Configuration still invalid: %v", err)
}
// Invalid parameters are now replaced with defaults
```

## Configuration Structure

The configuration is organized into the following sections:

### System Configuration
- Memory limits
- CPU isolation settings
- ZRAM compression settings

### Models Configuration
- LLM model paths and settings
- Draft model for speculative decoding
- DistilBERT, FastText, Whisper, Piper model paths

### Pipeline Configuration
- Reflex stage settings (confidence threshold, timeout)
- Router stage settings (timeout, embedding dimension)
- LLM stage settings (TTFT target, throughput, speculative decoding)

### Graph-RAG Configuration
- Database path
- Edge weight computation parameters
- Context retrieval settings
- Graph pruning thresholds

### Precomputation Configuration
- Probability threshold for pre-computation
- Idle CPU and duration thresholds
- Cache TTL settings

### MQTT Configuration
- Broker port and QoS settings
- Authentication configuration

### Telemetry Configuration
- Log path and file size limits
- Collection interval

### Audio Configuration
- Sample rate, channels, chunk size
- VAD threshold
- Echo cancellation settings

### Sockets Configuration
- Unix domain socket paths for IPC

## Validation Rules

The package validates all parameters according to the requirements:

- **Memory limit**: Must be between 0 and 8.0 GB
- **CPU cores**: Must be 0-3 for Raspberry Pi 4
- **Edge weights**: Must sum to 1.0
- **Embedding dimension**: Must be 768 (DistilBERT)
- **Sample rate**: Must be standard rate (8000, 16000, 22050, 44100, 48000)
- **MQTT QoS**: Must be 0, 1, or 2
- **Model paths**: Must not be empty
- And many more...

## Requirements Mapping

This implementation satisfies the following requirements:

- **14.1**: System reads configuration from YAML file at startup
- **14.2**: Creates default configuration with documented parameters when missing
- **14.3**: Validates all parameters against defined schemas
- **14.7**: Exposes configuration parameters for all system components

## Testing

Run tests with:

```bash
cd go
go test ./internal/config/... -v
```

The test suite includes:
- Default configuration validation
- Load/save functionality
- Missing file handling
- Invalid YAML handling
- All validation rules
- Default value application
- Edge cases for all parameters
