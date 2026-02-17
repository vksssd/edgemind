package config

import (
	"fmt"
	"os"
	"strings"
)

// ValidationError represents a configuration validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for %s: %s", e.Field, e.Message)
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	var msgs []string
	for _, err := range e {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

// Validate checks all configuration parameters against defined schemas
func (c *Config) Validate() error {
	var errors ValidationErrors

	// Validate system configuration
	errors = append(errors, c.validateSystem()...)

	// Validate models configuration
	errors = append(errors, c.validateModels()...)

	// Validate pipeline configuration
	errors = append(errors, c.validatePipeline()...)

	// Validate Graph-RAG configuration
	errors = append(errors, c.validateGraphRAG()...)

	// Validate precomputation configuration
	errors = append(errors, c.validatePrecomputation()...)

	// Validate MQTT configuration
	errors = append(errors, c.validateMQTT()...)

	// Validate telemetry configuration
	errors = append(errors, c.validateTelemetry()...)

	// Validate audio configuration
	errors = append(errors, c.validateAudio()...)

	// Validate sockets configuration
	errors = append(errors, c.validateSockets()...)

	if len(errors) > 0 {
		return errors
	}

	return nil
}

func (c *Config) validateSystem() []ValidationError {
	var errors []ValidationError

	// Memory limit must be positive and reasonable (max 8GB for RPi 4)
	if c.System.MemoryLimitGB <= 0 || c.System.MemoryLimitGB > 8.0 {
		errors = append(errors, ValidationError{
			Field:   "system.memory_limit_gb",
			Message: "must be between 0 and 8.0",
		})
	}

	// CPU cores must be valid (0-3 for RPi 4)
	if c.System.CPUIsolation.Enabled {
		if c.System.CPUIsolation.LLMCore < 0 || c.System.CPUIsolation.LLMCore > 3 {
			errors = append(errors, ValidationError{
				Field:   "system.cpu_isolation.llm_core",
				Message: "must be between 0 and 3",
			})
		}
		if c.System.CPUIsolation.AudioCore < 0 || c.System.CPUIsolation.AudioCore > 3 {
			errors = append(errors, ValidationError{
				Field:   "system.cpu_isolation.audio_core",
				Message: "must be between 0 and 3",
			})
		}
		if c.System.CPUIsolation.LLMCore == c.System.CPUIsolation.AudioCore {
			errors = append(errors, ValidationError{
				Field:   "system.cpu_isolation",
				Message: "llm_core and audio_core must be different",
			})
		}
	}

	// ZRAM size must be reasonable
	if c.System.ZRAM.Enabled {
		if c.System.ZRAM.SizeGB <= 0 || c.System.ZRAM.SizeGB > 4.0 {
			errors = append(errors, ValidationError{
				Field:   "system.zram.size_gb",
				Message: "must be between 0 and 4.0",
			})
		}
		validAlgorithms := []string{"lz4", "lzo", "zstd"}
		if !contains(validAlgorithms, c.System.ZRAM.Algorithm) {
			errors = append(errors, ValidationError{
				Field:   "system.zram.algorithm",
				Message: "must be one of: lz4, lzo, zstd",
			})
		}
	}

	return errors
}

func (c *Config) validateModels() []ValidationError {
	var errors []ValidationError

	// Validate LLM model
	if c.Models.LLM.Path == "" {
		errors = append(errors, ValidationError{
			Field:   "models.llm.path",
			Message: "must not be empty",
		})
	}
	if c.Models.LLM.ContextLength <= 0 || c.Models.LLM.ContextLength > 8192 {
		errors = append(errors, ValidationError{
			Field:   "models.llm.context_length",
			Message: "must be between 1 and 8192",
		})
	}
	if c.Models.LLM.BatchSize <= 0 || c.Models.LLM.BatchSize > 1024 {
		errors = append(errors, ValidationError{
			Field:   "models.llm.batch_size",
			Message: "must be between 1 and 1024",
		})
	}

	// Validate draft model
	if c.Models.Draft.Path == "" {
		errors = append(errors, ValidationError{
			Field:   "models.draft.path",
			Message: "must not be empty",
		})
	}

	// Validate other model paths
	if c.Models.DistilBERT.Path == "" {
		errors = append(errors, ValidationError{
			Field:   "models.distilbert.path",
			Message: "must not be empty",
		})
	}
	if c.Models.FastText.Path == "" {
		errors = append(errors, ValidationError{
			Field:   "models.fasttext.path",
			Message: "must not be empty",
		})
	}
	if c.Models.Whisper.Path == "" {
		errors = append(errors, ValidationError{
			Field:   "models.whisper.path",
			Message: "must not be empty",
		})
	}
	if c.Models.Piper.Path == "" {
		errors = append(errors, ValidationError{
			Field:   "models.piper.path",
			Message: "must not be empty",
		})
	}

	return errors
}

func (c *Config) validatePipeline() []ValidationError {
	var errors []ValidationError

	// Validate reflex stage
	if c.Pipeline.Reflex.ConfidenceThreshold < 0 || c.Pipeline.Reflex.ConfidenceThreshold > 1.0 {
		errors = append(errors, ValidationError{
			Field:   "pipeline.reflex.confidence_threshold",
			Message: "must be between 0 and 1.0",
		})
	}
	if c.Pipeline.Reflex.TimeoutMS <= 0 || c.Pipeline.Reflex.TimeoutMS > 1000 {
		errors = append(errors, ValidationError{
			Field:   "pipeline.reflex.timeout_ms",
			Message: "must be between 1 and 1000",
		})
	}

	// Validate router stage
	if c.Pipeline.Router.TimeoutMS <= 0 || c.Pipeline.Router.TimeoutMS > 5000 {
		errors = append(errors, ValidationError{
			Field:   "pipeline.router.timeout_ms",
			Message: "must be between 1 and 5000",
		})
	}
	if c.Pipeline.Router.EmbeddingDim != 768 {
		errors = append(errors, ValidationError{
			Field:   "pipeline.router.embedding_dim",
			Message: "must be 768 (DistilBERT embedding dimension)",
		})
	}

	// Validate LLM stage
	if c.Pipeline.LLM.TTFTTargetMS <= 0 || c.Pipeline.LLM.TTFTTargetMS > 10000 {
		errors = append(errors, ValidationError{
			Field:   "pipeline.llm.ttft_target_ms",
			Message: "must be between 1 and 10000",
		})
	}
	if c.Pipeline.LLM.ThroughputTargetTPS <= 0 || c.Pipeline.LLM.ThroughputTargetTPS > 100 {
		errors = append(errors, ValidationError{
			Field:   "pipeline.llm.throughput_target_tps",
			Message: "must be between 0 and 100",
		})
	}
	if c.Pipeline.LLM.SpeculativeDecoding.DraftTokens < 1 || c.Pipeline.LLM.SpeculativeDecoding.DraftTokens > 10 {
		errors = append(errors, ValidationError{
			Field:   "pipeline.llm.speculative_decoding.draft_tokens",
			Message: "must be between 1 and 10",
		})
	}

	return errors
}

func (c *Config) validateGraphRAG() []ValidationError {
	var errors []ValidationError

	// Validate database path
	if c.GraphRAG.DatabasePath == "" {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.database_path",
			Message: "must not be empty",
		})
	}

	// Validate edge weights sum to 1.0
	weightSum := c.GraphRAG.EdgeWeight.RecencyWeight +
		c.GraphRAG.EdgeWeight.FrequencyWeight +
		c.GraphRAG.EdgeWeight.RelevanceWeight
	if weightSum < 0.99 || weightSum > 1.01 {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.edge_weight",
			Message: "recency_weight + frequency_weight + relevance_weight must sum to 1.0",
		})
	}

	// Validate individual weights
	if c.GraphRAG.EdgeWeight.RecencyWeight < 0 || c.GraphRAG.EdgeWeight.RecencyWeight > 1.0 {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.edge_weight.recency_weight",
			Message: "must be between 0 and 1.0",
		})
	}
	if c.GraphRAG.EdgeWeight.FrequencyWeight < 0 || c.GraphRAG.EdgeWeight.FrequencyWeight > 1.0 {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.edge_weight.frequency_weight",
			Message: "must be between 0 and 1.0",
		})
	}
	if c.GraphRAG.EdgeWeight.RelevanceWeight < 0 || c.GraphRAG.EdgeWeight.RelevanceWeight > 1.0 {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.edge_weight.relevance_weight",
			Message: "must be between 0 and 1.0",
		})
	}
	if c.GraphRAG.EdgeWeight.RecencyHalflifeDays <= 0 {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.edge_weight.recency_halflife_days",
			Message: "must be positive",
		})
	}

	// Validate retrieval parameters
	if c.GraphRAG.Retrieval.MaxNodes <= 0 || c.GraphRAG.Retrieval.MaxNodes > 1000 {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.retrieval.max_nodes",
			Message: "must be between 1 and 1000",
		})
	}
	if c.GraphRAG.Retrieval.WeightThreshold < 0 || c.GraphRAG.Retrieval.WeightThreshold > 1.0 {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.retrieval.weight_threshold",
			Message: "must be between 0 and 1.0",
		})
	}
	if c.GraphRAG.Retrieval.MaxDepth <= 0 || c.GraphRAG.Retrieval.MaxDepth > 10 {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.retrieval.max_depth",
			Message: "must be between 1 and 10",
		})
	}

	// Validate pruning parameters
	if c.GraphRAG.Pruning.MaxNodes <= 0 {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.pruning.max_nodes",
			Message: "must be positive",
		})
	}
	if c.GraphRAG.Pruning.MinWeightThreshold < 0 || c.GraphRAG.Pruning.MinWeightThreshold > 1.0 {
		errors = append(errors, ValidationError{
			Field:   "graph_rag.pruning.min_weight_threshold",
			Message: "must be between 0 and 1.0",
		})
	}

	return errors
}

func (c *Config) validatePrecomputation() []ValidationError {
	var errors []ValidationError

	if c.Precomputation.ProbabilityThreshold < 0 || c.Precomputation.ProbabilityThreshold > 1.0 {
		errors = append(errors, ValidationError{
			Field:   "precomputation.probability_threshold",
			Message: "must be between 0 and 1.0",
		})
	}
	if c.Precomputation.IdleCPUThreshold < 0 || c.Precomputation.IdleCPUThreshold > 1.0 {
		errors = append(errors, ValidationError{
			Field:   "precomputation.idle_cpu_threshold",
			Message: "must be between 0 and 1.0",
		})
	}
	if c.Precomputation.IdleDurationSeconds < 0 {
		errors = append(errors, ValidationError{
			Field:   "precomputation.idle_duration_seconds",
			Message: "must be non-negative",
		})
	}
	if c.Precomputation.CacheTTLSeconds <= 0 {
		errors = append(errors, ValidationError{
			Field:   "precomputation.cache_ttl_seconds",
			Message: "must be positive",
		})
	}

	return errors
}

func (c *Config) validateMQTT() []ValidationError {
	var errors []ValidationError

	if c.MQTT.Port <= 0 || c.MQTT.Port > 65535 {
		errors = append(errors, ValidationError{
			Field:   "mqtt.port",
			Message: "must be between 1 and 65535",
		})
	}
	if c.MQTT.QoS < 0 || c.MQTT.QoS > 2 {
		errors = append(errors, ValidationError{
			Field:   "mqtt.qos",
			Message: "must be 0, 1, or 2",
		})
	}
	if c.MQTT.Auth.Enabled {
		if c.MQTT.Auth.Username == "" {
			errors = append(errors, ValidationError{
				Field:   "mqtt.auth.username",
				Message: "must not be empty when auth is enabled",
			})
		}
		if c.MQTT.Auth.PasswordFile == "" {
			errors = append(errors, ValidationError{
				Field:   "mqtt.auth.password_file",
				Message: "must not be empty when auth is enabled",
			})
		}
	}

	return errors
}

func (c *Config) validateTelemetry() []ValidationError {
	var errors []ValidationError

	if c.Telemetry.LogPath == "" {
		errors = append(errors, ValidationError{
			Field:   "telemetry.log_path",
			Message: "must not be empty",
		})
	}
	if c.Telemetry.MaxFileSizeMB <= 0 || c.Telemetry.MaxFileSizeMB > 10000 {
		errors = append(errors, ValidationError{
			Field:   "telemetry.max_file_size_mb",
			Message: "must be between 1 and 10000",
		})
	}
	if c.Telemetry.CollectionIntervalSeconds <= 0 || c.Telemetry.CollectionIntervalSeconds > 3600 {
		errors = append(errors, ValidationError{
			Field:   "telemetry.collection_interval_seconds",
			Message: "must be between 1 and 3600",
		})
	}

	return errors
}

func (c *Config) validateAudio() []ValidationError {
	var errors []ValidationError

	validSampleRates := []int{8000, 16000, 22050, 44100, 48000}
	if !containsInt(validSampleRates, c.Audio.SampleRate) {
		errors = append(errors, ValidationError{
			Field:   "audio.sample_rate",
			Message: "must be one of: 8000, 16000, 22050, 44100, 48000",
		})
	}
	if c.Audio.Channels != 1 && c.Audio.Channels != 2 {
		errors = append(errors, ValidationError{
			Field:   "audio.channels",
			Message: "must be 1 or 2",
		})
	}
	if c.Audio.ChunkSize <= 0 || c.Audio.ChunkSize > 8192 {
		errors = append(errors, ValidationError{
			Field:   "audio.chunk_size",
			Message: "must be between 1 and 8192",
		})
	}
	if c.Audio.VADThreshold < 0 || c.Audio.VADThreshold > 1.0 {
		errors = append(errors, ValidationError{
			Field:   "audio.vad_threshold",
			Message: "must be between 0 and 1.0",
		})
	}

	return errors
}

func (c *Config) validateSockets() []ValidationError {
	var errors []ValidationError

	if c.Sockets.LLMEngine == "" {
		errors = append(errors, ValidationError{
			Field:   "sockets.llm_engine",
			Message: "must not be empty",
		})
	}
	if c.Sockets.Orchestrator == "" {
		errors = append(errors, ValidationError{
			Field:   "sockets.orchestrator",
			Message: "must not be empty",
		})
	}
	if c.Sockets.Audio == "" {
		errors = append(errors, ValidationError{
			Field:   "sockets.audio",
			Message: "must not be empty",
		})
	}
	if c.Sockets.Classifier == "" {
		errors = append(errors, ValidationError{
			Field:   "sockets.classifier",
			Message: "must not be empty",
		})
	}

	return errors
}

// ApplyDefaults applies default values for any invalid parameters
func (c *Config) ApplyDefaults() {
	defaults := Default()

	// System defaults
	if c.System.MemoryLimitGB <= 0 || c.System.MemoryLimitGB > 8.0 {
		c.System.MemoryLimitGB = defaults.System.MemoryLimitGB
	}
	if c.System.ZRAM.Enabled {
		validAlgorithms := []string{"lz4", "lzo", "zstd"}
		if !contains(validAlgorithms, c.System.ZRAM.Algorithm) {
			c.System.ZRAM.Algorithm = defaults.System.ZRAM.Algorithm
		}
	}

	// Pipeline defaults
	if c.Pipeline.Reflex.ConfidenceThreshold < 0 || c.Pipeline.Reflex.ConfidenceThreshold > 1.0 {
		c.Pipeline.Reflex.ConfidenceThreshold = defaults.Pipeline.Reflex.ConfidenceThreshold
	}
	if c.Pipeline.Router.EmbeddingDim != 768 {
		c.Pipeline.Router.EmbeddingDim = defaults.Pipeline.Router.EmbeddingDim
	}

	// Graph-RAG defaults
	weightSum := c.GraphRAG.EdgeWeight.RecencyWeight +
		c.GraphRAG.EdgeWeight.FrequencyWeight +
		c.GraphRAG.EdgeWeight.RelevanceWeight
	if weightSum < 0.99 || weightSum > 1.01 {
		c.GraphRAG.EdgeWeight = defaults.GraphRAG.EdgeWeight
	}

	// Audio defaults
	validSampleRates := []int{8000, 16000, 22050, 44100, 48000}
	if !containsInt(validSampleRates, c.Audio.SampleRate) {
		c.Audio.SampleRate = defaults.Audio.SampleRate
	}
}

// ValidateOrDefault validates the configuration and applies defaults for invalid parameters
func (c *Config) ValidateOrDefault() error {
	err := c.Validate()
	if err != nil {
		// Log validation errors
		if validationErrs, ok := err.(ValidationErrors); ok {
			for _, valErr := range validationErrs {
				fmt.Fprintf(os.Stderr, "WARNING: %s\n", valErr.Error())
			}
		}
		
		// Apply defaults for invalid parameters
		c.ApplyDefaults()
		
		// Validate again after applying defaults
		if err := c.Validate(); err != nil {
			return fmt.Errorf("configuration still invalid after applying defaults: %w", err)
		}
	}
	return nil
}

// Helper functions
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func containsInt(slice []int, item int) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
