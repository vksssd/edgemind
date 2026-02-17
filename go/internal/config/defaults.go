package config

// Default returns a configuration with all default values documented
func Default() *Config {
	return &Config{
		System: SystemConfig{
			MemoryLimitGB: 6.0,
			CPUIsolation: CPUIsolationConfig{
				Enabled:   false, // Set to true on Raspberry Pi with proper kernel config
				LLMCore:   2,
				AudioCore: 3,
			},
			ZRAM: ZRAMConfig{
				Enabled:   false, // Set to true on Raspberry Pi
				SizeGB:    2.0,
				Algorithm: "lz4",
			},
		},
		Models: ModelsConfig{
			LLM: LLMModelConfig{
				Path:          "/opt/edgemind/models/llama-3-8b-q4.gguf",
				Quantization:  "q4_0",
				ContextLength: 4096,
				BatchSize:     512,
			},
			Draft: DraftModelConfig{
				Path:         "/opt/edgemind/models/llama-160m-q8.gguf",
				Quantization: "q8_0",
			},
			DistilBERT: DistilBERTModelConfig{
				Path:         "/opt/edgemind/models/distilbert-base",
				Quantization: "int8",
			},
			FastText: FastTextModelConfig{
				Path: "/opt/edgemind/models/fasttext-commands.bin",
			},
			Whisper: WhisperModelConfig{
				Path: "/opt/edgemind/models/whisper-small",
			},
			Piper: PiperModelConfig{
				Path: "/opt/edgemind/models/piper-en-us",
			},
		},
		Pipeline: PipelineConfig{
			Reflex: ReflexConfig{
				ConfidenceThreshold: 0.95,
				TimeoutMS:           10,
			},
			Router: RouterConfig{
				TimeoutMS:    200,
				EmbeddingDim: 768,
			},
			LLM: LLMConfig{
				TTFTTargetMS:        1200,
				ThroughputTargetTPS: 5.0,
				SpeculativeDecoding: SpeculativeDecodingConfig{
					Enabled:     true,
					DraftTokens: 4,
				},
			},
		},
		GraphRAG: GraphRAGConfig{
			DatabasePath: "/var/lib/edgemind/knowledge.db",
			EdgeWeight: EdgeWeightConfig{
				RecencyWeight:       0.3,
				FrequencyWeight:     0.2,
				RelevanceWeight:     0.5,
				RecencyHalflifeDays: 7.0,
			},
			Retrieval: RetrievalConfig{
				MaxNodes:        10,
				WeightThreshold: 0.3,
				MaxDepth:        3,
			},
			Pruning: PruningConfig{
				MaxNodes:           10000,
				MinWeightThreshold: 0.2,
			},
		},
		Precomputation: PrecomputationConfig{
			Enabled:              true,
			ProbabilityThreshold: 0.7,
			IdleCPUThreshold:     0.8,
			IdleDurationSeconds:  2.0,
			CacheTTLSeconds:      300,
		},
		MQTT: MQTTConfig{
			Enabled: true,
			Port:    1883,
			Auth: AuthConfig{
				Enabled:      true,
				Username:     "edgemind",
				PasswordFile: "/etc/edgemind/mqtt_password",
			},
			QoS: 1,
		},
		Telemetry: TelemetryConfig{
			Enabled:                   true,
			LogPath:                   "/var/log/edgemind/telemetry",
			MaxFileSizeMB:             100,
			CollectionIntervalSeconds: 5,
		},
		Audio: AudioConfig{
			SampleRate:       16000,
			Channels:         1,
			ChunkSize:        1024,
			VADThreshold:     0.5,
			EchoCancellation: true,
		},
		Sockets: SocketsConfig{
			LLMEngine:    "/tmp/edgemind-llm.sock",
			Orchestrator: "/tmp/edgemind-orchestrator.sock",
			Audio:        "/tmp/edgemind-audio.sock",
			Classifier:   "/tmp/edgemind-classifier.sock",
		},
	}
}
