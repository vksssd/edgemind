package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	// Test that default configuration is valid
	if err := cfg.Validate(); err != nil {
		t.Errorf("Default configuration is invalid: %v", err)
	}

	// Test specific default values match requirements
	if cfg.System.MemoryLimitGB != 6.0 {
		t.Errorf("Expected memory limit 6.0, got %f", cfg.System.MemoryLimitGB)
	}
	if cfg.Pipeline.Reflex.ConfidenceThreshold != 0.95 {
		t.Errorf("Expected reflex confidence threshold 0.95, got %f", cfg.Pipeline.Reflex.ConfidenceThreshold)
	}
	if cfg.Pipeline.Router.EmbeddingDim != 768 {
		t.Errorf("Expected embedding dim 768, got %d", cfg.Pipeline.Router.EmbeddingDim)
	}
	if cfg.GraphRAG.EdgeWeight.RecencyWeight+cfg.GraphRAG.EdgeWeight.FrequencyWeight+cfg.GraphRAG.EdgeWeight.RelevanceWeight < 0.99 ||
		cfg.GraphRAG.EdgeWeight.RecencyWeight+cfg.GraphRAG.EdgeWeight.FrequencyWeight+cfg.GraphRAG.EdgeWeight.RelevanceWeight > 1.01 {
		t.Errorf("Edge weights do not sum to 1.0")
	}
}

func TestLoadOrDefault_MissingFile(t *testing.T) {
	// Create temporary directory
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Load configuration (file doesn't exist)
	cfg, err := LoadOrDefault(configPath)
	if err != nil {
		t.Fatalf("LoadOrDefault failed: %v", err)
	}

	// Verify default configuration was created
	if cfg.System.MemoryLimitGB != 6.0 {
		t.Errorf("Expected default memory limit 6.0, got %f", cfg.System.MemoryLimitGB)
	}

	// Verify file was created
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("Configuration file was not created")
	}
}

func TestLoadOrDefault_ExistingFile(t *testing.T) {
	// Create temporary directory
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Create a custom configuration
	customCfg := Default()
	customCfg.System.MemoryLimitGB = 5.0
	if err := customCfg.Save(configPath); err != nil {
		t.Fatalf("Failed to save custom config: %v", err)
	}

	// Load configuration
	cfg, err := LoadOrDefault(configPath)
	if err != nil {
		t.Fatalf("LoadOrDefault failed: %v", err)
	}

	// Verify custom value was loaded
	if cfg.System.MemoryLimitGB != 5.0 {
		t.Errorf("Expected custom memory limit 5.0, got %f", cfg.System.MemoryLimitGB)
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	// Create temporary directory
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Write invalid YAML
	invalidYAML := "system:\n  memory_limit_gb: [invalid"
	if err := os.WriteFile(configPath, []byte(invalidYAML), 0644); err != nil {
		t.Fatalf("Failed to write invalid YAML: %v", err)
	}

	// Attempt to load
	_, err := Load(configPath)
	if err == nil {
		t.Error("Expected error for invalid YAML, got nil")
	}
}

func TestValidation_InvalidMemoryLimit(t *testing.T) {
	cfg := Default()
	cfg.System.MemoryLimitGB = -1.0

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for negative memory limit")
	}

	// Test upper bound
	cfg.System.MemoryLimitGB = 10.0
	err = cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for memory limit > 8GB")
	}
}

func TestValidation_InvalidCPUCores(t *testing.T) {
	cfg := Default()
	cfg.System.CPUIsolation.Enabled = true
	cfg.System.CPUIsolation.LLMCore = 5 // Invalid for RPi 4

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for invalid CPU core")
	}

	// Test same core for LLM and audio
	cfg.System.CPUIsolation.LLMCore = 2
	cfg.System.CPUIsolation.AudioCore = 2
	err = cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for same CPU core")
	}
}

func TestValidation_InvalidEdgeWeights(t *testing.T) {
	cfg := Default()
	cfg.GraphRAG.EdgeWeight.RecencyWeight = 0.5
	cfg.GraphRAG.EdgeWeight.FrequencyWeight = 0.5
	cfg.GraphRAG.EdgeWeight.RelevanceWeight = 0.5 // Sum > 1.0

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for edge weights not summing to 1.0")
	}
}

func TestValidation_InvalidEmbeddingDim(t *testing.T) {
	cfg := Default()
	cfg.Pipeline.Router.EmbeddingDim = 512 // Must be 768 for DistilBERT

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for incorrect embedding dimension")
	}
}

func TestValidation_InvalidMQTTQoS(t *testing.T) {
	cfg := Default()
	cfg.MQTT.QoS = 3 // Valid values are 0, 1, 2

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for invalid MQTT QoS")
	}
}

func TestValidation_InvalidSampleRate(t *testing.T) {
	cfg := Default()
	cfg.Audio.SampleRate = 12000 // Not a standard sample rate

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for invalid sample rate")
	}
}

func TestValidation_EmptyModelPaths(t *testing.T) {
	cfg := Default()
	cfg.Models.LLM.Path = ""

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for empty LLM model path")
	}
}

func TestValidation_EmptySocketPaths(t *testing.T) {
	cfg := Default()
	cfg.Sockets.LLMEngine = ""

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for empty socket path")
	}
}

func TestApplyDefaults_InvalidMemoryLimit(t *testing.T) {
	cfg := Default()
	cfg.System.MemoryLimitGB = -1.0

	cfg.ApplyDefaults()

	if cfg.System.MemoryLimitGB != 6.0 {
		t.Errorf("Expected default memory limit 6.0 after ApplyDefaults, got %f", cfg.System.MemoryLimitGB)
	}
}

func TestApplyDefaults_InvalidEdgeWeights(t *testing.T) {
	cfg := Default()
	cfg.GraphRAG.EdgeWeight.RecencyWeight = 0.5
	cfg.GraphRAG.EdgeWeight.FrequencyWeight = 0.5
	cfg.GraphRAG.EdgeWeight.RelevanceWeight = 0.5

	cfg.ApplyDefaults()

	// Check that defaults were applied
	weightSum := cfg.GraphRAG.EdgeWeight.RecencyWeight +
		cfg.GraphRAG.EdgeWeight.FrequencyWeight +
		cfg.GraphRAG.EdgeWeight.RelevanceWeight
	if weightSum < 0.99 || weightSum > 1.01 {
		t.Errorf("Edge weights still invalid after ApplyDefaults: sum = %f", weightSum)
	}
}

func TestApplyDefaults_InvalidSampleRate(t *testing.T) {
	cfg := Default()
	cfg.Audio.SampleRate = 12000

	cfg.ApplyDefaults()

	if cfg.Audio.SampleRate != 16000 {
		t.Errorf("Expected default sample rate 16000 after ApplyDefaults, got %d", cfg.Audio.SampleRate)
	}
}

func TestValidateOrDefault(t *testing.T) {
	cfg := Default()
	cfg.System.MemoryLimitGB = -1.0
	cfg.Audio.SampleRate = 12000

	// ValidateOrDefault should apply defaults and succeed
	err := cfg.ValidateOrDefault()
	if err != nil {
		t.Errorf("ValidateOrDefault failed: %v", err)
	}

	// Check that defaults were applied
	if cfg.System.MemoryLimitGB != 6.0 {
		t.Errorf("Expected default memory limit 6.0, got %f", cfg.System.MemoryLimitGB)
	}
	if cfg.Audio.SampleRate != 16000 {
		t.Errorf("Expected default sample rate 16000, got %d", cfg.Audio.SampleRate)
	}
}

func TestSaveAndLoad(t *testing.T) {
	// Create temporary directory
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Create and save configuration
	originalCfg := Default()
	originalCfg.System.MemoryLimitGB = 5.5
	originalCfg.Pipeline.Reflex.ConfidenceThreshold = 0.90

	if err := originalCfg.Save(configPath); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	// Load configuration
	loadedCfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Verify values match
	if loadedCfg.System.MemoryLimitGB != 5.5 {
		t.Errorf("Expected memory limit 5.5, got %f", loadedCfg.System.MemoryLimitGB)
	}
	if loadedCfg.Pipeline.Reflex.ConfidenceThreshold != 0.90 {
		t.Errorf("Expected confidence threshold 0.90, got %f", loadedCfg.Pipeline.Reflex.ConfidenceThreshold)
	}
}

func TestValidation_MQTTAuthRequirements(t *testing.T) {
	cfg := Default()
	cfg.MQTT.Auth.Enabled = true
	cfg.MQTT.Auth.Username = ""

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for empty username when auth is enabled")
	}

	cfg.MQTT.Auth.Username = "edgemind"
	cfg.MQTT.Auth.PasswordFile = ""

	err = cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for empty password file when auth is enabled")
	}
}

func TestValidation_ZRAMAlgorithm(t *testing.T) {
	cfg := Default()
	cfg.System.ZRAM.Enabled = true
	cfg.System.ZRAM.Algorithm = "invalid"

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for invalid ZRAM algorithm")
	}

	// Test valid algorithms
	validAlgorithms := []string{"lz4", "lzo", "zstd"}
	for _, algo := range validAlgorithms {
		cfg.System.ZRAM.Algorithm = algo
		if err := cfg.Validate(); err != nil {
			t.Errorf("Expected no error for valid algorithm %s, got: %v", algo, err)
		}
	}
}

func TestValidation_ContextLength(t *testing.T) {
	cfg := Default()
	cfg.Models.LLM.ContextLength = 0

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for zero context length")
	}

	cfg.Models.LLM.ContextLength = 10000
	err = cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for context length > 8192")
	}
}

func TestValidation_SpeculativeDecodingTokens(t *testing.T) {
	cfg := Default()
	cfg.Pipeline.LLM.SpeculativeDecoding.DraftTokens = 0

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for zero draft tokens")
	}

	cfg.Pipeline.LLM.SpeculativeDecoding.DraftTokens = 15
	err = cfg.Validate()
	if err == nil {
		t.Error("Expected validation error for draft tokens > 10")
	}
}
