package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the complete EdgeMind system configuration
type Config struct {
	System         SystemConfig         `yaml:"system"`
	Models         ModelsConfig         `yaml:"models"`
	Pipeline       PipelineConfig       `yaml:"pipeline"`
	GraphRAG       GraphRAGConfig       `yaml:"graph_rag"`
	Precomputation PrecomputationConfig `yaml:"precomputation"`
	MQTT           MQTTConfig           `yaml:"mqtt"`
	Telemetry      TelemetryConfig      `yaml:"telemetry"`
	Audio          AudioConfig          `yaml:"audio"`
	Sockets        SocketsConfig        `yaml:"sockets"`
}

// SystemConfig contains system-level parameters
type SystemConfig struct {
	MemoryLimitGB float64           `yaml:"memory_limit_gb"`
	CPUIsolation  CPUIsolationConfig `yaml:"cpu_isolation"`
	ZRAM          ZRAMConfig         `yaml:"zram"`
}

// CPUIsolationConfig contains CPU isolation settings
type CPUIsolationConfig struct {
	Enabled   bool `yaml:"enabled"`
	LLMCore   int  `yaml:"llm_core"`
	AudioCore int  `yaml:"audio_core"`
}

// ZRAMConfig contains ZRAM compression settings
type ZRAMConfig struct {
	Enabled   bool    `yaml:"enabled"`
	SizeGB    float64 `yaml:"size_gb"`
	Algorithm string  `yaml:"algorithm"`
}

// ModelsConfig contains paths and settings for all models
type ModelsConfig struct {
	LLM        LLMModelConfig        `yaml:"llm"`
	Draft      DraftModelConfig      `yaml:"draft"`
	DistilBERT DistilBERTModelConfig `yaml:"distilbert"`
	FastText   FastTextModelConfig   `yaml:"fasttext"`
	Whisper    WhisperModelConfig    `yaml:"whisper"`
	Piper      PiperModelConfig      `yaml:"piper"`
}

// LLMModelConfig contains LLM model settings
type LLMModelConfig struct {
	Path          string `yaml:"path"`
	Quantization  string `yaml:"quantization"`
	ContextLength int    `yaml:"context_length"`
	BatchSize     int    `yaml:"batch_size"`
}

// DraftModelConfig contains draft model settings for speculative decoding
type DraftModelConfig struct {
	Path         string `yaml:"path"`
	Quantization string `yaml:"quantization"`
}

// DistilBERTModelConfig contains DistilBERT model settings
type DistilBERTModelConfig struct {
	Path         string `yaml:"path"`
	Quantization string `yaml:"quantization"`
}

// FastTextModelConfig contains FastText model settings
type FastTextModelConfig struct {
	Path string `yaml:"path"`
}

// WhisperModelConfig contains Whisper model settings
type WhisperModelConfig struct {
	Path string `yaml:"path"`
}

// PiperModelConfig contains Piper TTS model settings
type PiperModelConfig struct {
	Path string `yaml:"path"`
}

// PipelineConfig contains settings for the three-stage pipeline
type PipelineConfig struct {
	Reflex ReflexConfig `yaml:"reflex"`
	Router RouterConfig `yaml:"router"`
	LLM    LLMConfig    `yaml:"llm"`
}

// ReflexConfig contains reflex stage settings
type ReflexConfig struct {
	ConfidenceThreshold float64 `yaml:"confidence_threshold"`
	TimeoutMS           int     `yaml:"timeout_ms"`
}

// RouterConfig contains router stage settings
type RouterConfig struct {
	TimeoutMS    int `yaml:"timeout_ms"`
	EmbeddingDim int `yaml:"embedding_dim"`
}

// LLMConfig contains LLM stage settings
type LLMConfig struct {
	TTFTTargetMS        int                      `yaml:"ttft_target_ms"`
	ThroughputTargetTPS float64                  `yaml:"throughput_target_tps"`
	SpeculativeDecoding SpeculativeDecodingConfig `yaml:"speculative_decoding"`
}

// SpeculativeDecodingConfig contains speculative decoding settings
type SpeculativeDecodingConfig struct {
	Enabled     bool `yaml:"enabled"`
	DraftTokens int  `yaml:"draft_tokens"`
}

// GraphRAGConfig contains Graph-RAG settings
type GraphRAGConfig struct {
	DatabasePath string           `yaml:"database_path"`
	EdgeWeight   EdgeWeightConfig `yaml:"edge_weight"`
	Retrieval    RetrievalConfig  `yaml:"retrieval"`
	Pruning      PruningConfig    `yaml:"pruning"`
}

// EdgeWeightConfig contains edge weight computation parameters
type EdgeWeightConfig struct {
	RecencyWeight        float64 `yaml:"recency_weight"`
	FrequencyWeight      float64 `yaml:"frequency_weight"`
	RelevanceWeight      float64 `yaml:"relevance_weight"`
	RecencyHalflifeDays  float64 `yaml:"recency_halflife_days"`
}

// RetrievalConfig contains context retrieval parameters
type RetrievalConfig struct {
	MaxNodes        int     `yaml:"max_nodes"`
	WeightThreshold float64 `yaml:"weight_threshold"`
	MaxDepth        int     `yaml:"max_depth"`
}

// PruningConfig contains graph pruning parameters
type PruningConfig struct {
	MaxNodes           int     `yaml:"max_nodes"`
	MinWeightThreshold float64 `yaml:"min_weight_threshold"`
}

// PrecomputationConfig contains predictive pre-computation settings
type PrecomputationConfig struct {
	Enabled              bool    `yaml:"enabled"`
	ProbabilityThreshold float64 `yaml:"probability_threshold"`
	IdleCPUThreshold     float64 `yaml:"idle_cpu_threshold"`
	IdleDurationSeconds  float64 `yaml:"idle_duration_seconds"`
	CacheTTLSeconds      int     `yaml:"cache_ttl_seconds"`
}

// MQTTConfig contains MQTT broker settings
type MQTTConfig struct {
	Enabled bool       `yaml:"enabled"`
	Port    int        `yaml:"port"`
	Auth    AuthConfig `yaml:"auth"`
	QoS     int        `yaml:"qos"`
}

// AuthConfig contains MQTT authentication settings
type AuthConfig struct {
	Enabled      bool   `yaml:"enabled"`
	Username     string `yaml:"username"`
	PasswordFile string `yaml:"password_file"`
}

// TelemetryConfig contains telemetry collection settings
type TelemetryConfig struct {
	Enabled                   bool   `yaml:"enabled"`
	LogPath                   string `yaml:"log_path"`
	MaxFileSizeMB             int    `yaml:"max_file_size_mb"`
	CollectionIntervalSeconds int    `yaml:"collection_interval_seconds"`
}

// AudioConfig contains audio pipeline settings
type AudioConfig struct {
	SampleRate        int     `yaml:"sample_rate"`
	Channels          int     `yaml:"channels"`
	ChunkSize         int     `yaml:"chunk_size"`
	VADThreshold      float64 `yaml:"vad_threshold"`
	EchoCancellation  bool    `yaml:"echo_cancellation"`
}

// SocketsConfig contains Unix domain socket paths
type SocketsConfig struct {
	LLMEngine    string `yaml:"llm_engine"`
	Orchestrator string `yaml:"orchestrator"`
	Audio        string `yaml:"audio"`
	Classifier   string `yaml:"classifier"`
}

// Load reads and parses a YAML configuration file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config YAML: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// LoadOrDefault attempts to load configuration from path, or creates default if missing
func LoadOrDefault(path string) (*Config, error) {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Create default configuration
		cfg := Default()
		
		// Create directory if needed
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create config directory: %w", err)
		}

		// Write default configuration
		if err := cfg.Save(path); err != nil {
			return nil, fmt.Errorf("failed to save default config: %w", err)
		}

		return cfg, nil
	}

	// Load existing configuration
	return Load(path)
}

// Save writes the configuration to a YAML file
func (c *Config) Save(path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
