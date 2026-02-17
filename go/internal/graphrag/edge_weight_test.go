package graphrag

import (
	"math"
	"testing"
	"time"
)

func TestComputeEdgeWeight(t *testing.T) {
	config := DefaultEdgeWeightConfig()
	computer := NewEdgeWeightComputer(config)
	
	currentTime := time.Now()
	lastUpdated := currentTime.Add(-7 * 24 * time.Hour) // 7 days ago
	
	// Create test embeddings (768-dim)
	queryEmbedding := make([]float32, 768)
	entityEmbedding := make([]float32, 768)
	
	// Set identical embeddings for perfect similarity
	for i := 0; i < 768; i++ {
		queryEmbedding[i] = 1.0
		entityEmbedding[i] = 1.0
	}
	
	weight := computer.ComputeEdgeWeight(
		lastUpdated,
		10,           // accessCount
		"person",     // entityType
		10.0,         // typeAvgFrequency
		queryEmbedding,
		entityEmbedding,
		currentTime,
	)
	
	// Weight should be between 0 and 1
	if weight < 0 || weight > 1 {
		t.Errorf("Weight out of range: %f", weight)
	}
	
	// With perfect similarity (1.0) and 7-day half-life at 7 days (0.5 recency),
	// and normalized frequency of 1.0 (0.5 frequency score):
	// weight = 0.3 * 0.5 + 0.2 * 0.5 + 0.5 * 1.0 = 0.15 + 0.1 + 0.5 = 0.75
	expectedWeight := 0.75
	if math.Abs(weight-expectedWeight) > 0.01 {
		t.Errorf("Expected weight ~%f, got %f", expectedWeight, weight)
	}
}

func TestRecencyScore(t *testing.T) {
	config := DefaultEdgeWeightConfig()
	computer := NewEdgeWeightComputer(config)
	
	currentTime := time.Now()
	
	tests := []struct {
		name          string
		daysAgo       float64
		expectedScore float64
		tolerance     float64
	}{
		{
			name:          "Just updated",
			daysAgo:       0,
			expectedScore: 1.0,
			tolerance:     0.01,
		},
		{
			name:          "7 days ago (half-life)",
			daysAgo:       7,
			expectedScore: 0.5,
			tolerance:     0.01,
		},
		{
			name:          "14 days ago (two half-lives)",
			daysAgo:       14,
			expectedScore: 0.25,
			tolerance:     0.01,
		},
		{
			name:          "21 days ago (three half-lives)",
			daysAgo:       21,
			expectedScore: 0.125,
			tolerance:     0.01,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lastUpdated := currentTime.Add(-time.Duration(tt.daysAgo*24) * time.Hour)
			score := computer.computeRecencyScore(lastUpdated, currentTime)
			
			if math.Abs(score-tt.expectedScore) > tt.tolerance {
				t.Errorf("Expected recency score ~%f, got %f", tt.expectedScore, score)
			}
		})
	}
}

func TestFrequencyScore(t *testing.T) {
	config := DefaultEdgeWeightConfig()
	computer := NewEdgeWeightComputer(config)
	
	tests := []struct {
		name              string
		accessCount       int64
		typeAvgFrequency  float64
		expectedScore     float64
		tolerance         float64
	}{
		{
			name:              "Average frequency",
			accessCount:       10,
			typeAvgFrequency:  10.0,
			expectedScore:     0.5, // min(10/10, 2.0) / 2.0 = 1.0 / 2.0 = 0.5
			tolerance:         0.01,
		},
		{
			name:              "Double average frequency",
			accessCount:       20,
			typeAvgFrequency:  10.0,
			expectedScore:     1.0, // min(20/10, 2.0) / 2.0 = 2.0 / 2.0 = 1.0
			tolerance:         0.01,
		},
		{
			name:              "Triple average frequency (capped)",
			accessCount:       30,
			typeAvgFrequency:  10.0,
			expectedScore:     1.0, // min(30/10, 2.0) / 2.0 = 2.0 / 2.0 = 1.0 (capped)
			tolerance:         0.01,
		},
		{
			name:              "Half average frequency",
			accessCount:       5,
			typeAvgFrequency:  10.0,
			expectedScore:     0.25, // min(5/10, 2.0) / 2.0 = 0.5 / 2.0 = 0.25
			tolerance:         0.01,
		},
		{
			name:              "Zero average frequency",
			accessCount:       10,
			typeAvgFrequency:  0.0,
			expectedScore:     0.5, // min(10/10, 2.0) / 2.0 = 1.0 / 2.0 = 0.5 (fallback)
			tolerance:         0.01,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := computer.computeFrequencyScore(tt.accessCount, tt.typeAvgFrequency)
			
			if math.Abs(score-tt.expectedScore) > tt.tolerance {
				t.Errorf("Expected frequency score ~%f, got %f", tt.expectedScore, score)
			}
		})
	}
}

func TestRelevanceScore(t *testing.T) {
	config := DefaultEdgeWeightConfig()
	computer := NewEdgeWeightComputer(config)
	
	tests := []struct {
		name              string
		queryEmbedding    []float32
		entityEmbedding   []float32
		expectedScore     float64
		tolerance         float64
	}{
		{
			name:              "Identical embeddings",
			queryEmbedding:    []float32{1.0, 0.0, 0.0},
			entityEmbedding:   []float32{1.0, 0.0, 0.0},
			expectedScore:     1.0,
			tolerance:         0.01,
		},
		{
			name:              "Orthogonal embeddings",
			queryEmbedding:    []float32{1.0, 0.0, 0.0},
			entityEmbedding:   []float32{0.0, 1.0, 0.0},
			expectedScore:     0.0,
			tolerance:         0.01,
		},
		{
			name:              "Opposite embeddings",
			queryEmbedding:    []float32{1.0, 0.0, 0.0},
			entityEmbedding:   []float32{-1.0, 0.0, 0.0},
			expectedScore:     -1.0,
			tolerance:         0.01,
		},
		{
			name:              "45-degree angle",
			queryEmbedding:    []float32{1.0, 0.0},
			entityEmbedding:   []float32{1.0, 1.0},
			expectedScore:     0.707, // cos(45°) ≈ 0.707
			tolerance:         0.01,
		},
		{
			name:              "Empty embeddings",
			queryEmbedding:    []float32{},
			entityEmbedding:   []float32{},
			expectedScore:     0.0,
			tolerance:         0.01,
		},
		{
			name:              "Mismatched dimensions",
			queryEmbedding:    []float32{1.0, 0.0},
			entityEmbedding:   []float32{1.0, 0.0, 0.0},
			expectedScore:     0.0,
			tolerance:         0.01,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := computer.computeRelevanceScore(tt.queryEmbedding, tt.entityEmbedding)
			
			if math.Abs(score-tt.expectedScore) > tt.tolerance {
				t.Errorf("Expected relevance score ~%f, got %f", tt.expectedScore, score)
			}
		})
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name          string
		a             []float32
		b             []float32
		expectedScore float64
		tolerance     float64
	}{
		{
			name:          "Identical vectors",
			a:             []float32{1.0, 2.0, 3.0},
			b:             []float32{1.0, 2.0, 3.0},
			expectedScore: 1.0,
			tolerance:     0.01,
		},
		{
			name:          "Scaled vectors",
			a:             []float32{1.0, 2.0, 3.0},
			b:             []float32{2.0, 4.0, 6.0},
			expectedScore: 1.0,
			tolerance:     0.01,
		},
		{
			name:          "Zero vector",
			a:             []float32{0.0, 0.0, 0.0},
			b:             []float32{1.0, 2.0, 3.0},
			expectedScore: 0.0,
			tolerance:     0.01,
		},
		{
			name:          "Different lengths",
			a:             []float32{1.0, 2.0},
			b:             []float32{1.0, 2.0, 3.0},
			expectedScore: 0.0,
			tolerance:     0.01,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := cosineSimilarity(tt.a, tt.b)
			
			if math.Abs(score-tt.expectedScore) > tt.tolerance {
				t.Errorf("Expected cosine similarity ~%f, got %f", tt.expectedScore, score)
			}
		})
	}
}

func TestEdgeWeightWithRealWorldScenario(t *testing.T) {
	config := DefaultEdgeWeightConfig()
	computer := NewEdgeWeightComputer(config)
	
	currentTime := time.Now()
	
	// Scenario: Recent, frequently accessed entity with high semantic relevance
	lastUpdated := currentTime.Add(-1 * 24 * time.Hour) // 1 day ago
	accessCount := int64(50)
	typeAvgFrequency := 25.0
	
	// High semantic similarity (0.9)
	queryEmbedding := make([]float32, 768)
	entityEmbedding := make([]float32, 768)
	for i := 0; i < 768; i++ {
		queryEmbedding[i] = float32(i) / 768.0
		entityEmbedding[i] = float32(i) / 768.0 * 0.95 // Slightly different
	}
	
	weight := computer.ComputeEdgeWeight(
		lastUpdated,
		accessCount,
		"person",
		typeAvgFrequency,
		queryEmbedding,
		entityEmbedding,
		currentTime,
	)
	
	// Should have high weight due to recent access, high frequency, and high relevance
	if weight < 0.8 {
		t.Errorf("Expected high weight for recent, frequent, relevant entity, got %f", weight)
	}
}

func TestEdgeWeightWithOldUnusedEntity(t *testing.T) {
	config := DefaultEdgeWeightConfig()
	computer := NewEdgeWeightComputer(config)
	
	currentTime := time.Now()
	
	// Scenario: Old, rarely accessed entity with low semantic relevance
	lastUpdated := currentTime.Add(-30 * 24 * time.Hour) // 30 days ago
	accessCount := int64(2)
	typeAvgFrequency := 25.0
	
	// Low semantic similarity (orthogonal vectors)
	queryEmbedding := make([]float32, 768)
	entityEmbedding := make([]float32, 768)
	for i := 0; i < 384; i++ {
		queryEmbedding[i] = 1.0
	}
	for i := 384; i < 768; i++ {
		entityEmbedding[i] = 1.0
	}
	
	weight := computer.ComputeEdgeWeight(
		lastUpdated,
		accessCount,
		"person",
		typeAvgFrequency,
		queryEmbedding,
		entityEmbedding,
		currentTime,
	)
	
	// Should have low weight due to old access, low frequency, and low relevance
	if weight > 0.2 {
		t.Errorf("Expected low weight for old, infrequent, irrelevant entity, got %f", weight)
	}
}

func TestCustomWeightConfiguration(t *testing.T) {
	// Test with custom weights favoring recency
	config := EdgeWeightConfig{
		RecencyWeight:   0.7,
		FrequencyWeight: 0.1,
		RelevanceWeight: 0.2,
		RecencyHalfLife: 7.0,
	}
	computer := NewEdgeWeightComputer(config)
	
	currentTime := time.Now()
	lastUpdated := currentTime // Just updated
	
	queryEmbedding := []float32{1.0, 0.0, 0.0}
	entityEmbedding := []float32{0.0, 1.0, 0.0} // Orthogonal (relevance = 0)
	
	weight := computer.ComputeEdgeWeight(
		lastUpdated,
		10,
		"person",
		10.0,
		queryEmbedding,
		entityEmbedding,
		currentTime,
	)
	
	// With recency=1.0, frequency=0.5, relevance=0.0:
	// weight = 0.7 * 1.0 + 0.1 * 0.5 + 0.2 * 0.0 = 0.75
	expectedWeight := 0.75
	if math.Abs(weight-expectedWeight) > 0.01 {
		t.Errorf("Expected weight ~%f with custom config, got %f", expectedWeight, weight)
	}
}
