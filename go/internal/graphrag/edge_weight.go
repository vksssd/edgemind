package graphrag

import (
	"math"
	"time"
)

// EdgeWeightConfig holds configuration for edge weight computation
type EdgeWeightConfig struct {
	RecencyWeight   float64 // Weight for recency component (default: 0.3)
	FrequencyWeight float64 // Weight for frequency component (default: 0.2)
	RelevanceWeight float64 // Weight for semantic relevance component (default: 0.5)
	RecencyHalfLife float64 // Half-life for exponential decay in days (default: 7.0)
}

// DefaultEdgeWeightConfig returns the default configuration
func DefaultEdgeWeightConfig() EdgeWeightConfig {
	return EdgeWeightConfig{
		RecencyWeight:   0.3,
		FrequencyWeight: 0.2,
		RelevanceWeight: 0.5,
		RecencyHalfLife: 7.0,
	}
}

// EdgeWeightComputer computes dynamic edge weights based on recency, frequency, and relevance
type EdgeWeightComputer struct {
	config EdgeWeightConfig
}

// NewEdgeWeightComputer creates a new edge weight computer with the given configuration
func NewEdgeWeightComputer(config EdgeWeightConfig) *EdgeWeightComputer {
	return &EdgeWeightComputer{
		config: config,
	}
}

// ComputeEdgeWeight computes the dynamic weight for an edge
// Parameters:
//   - lastUpdated: timestamp when the edge was last updated
//   - accessCount: number of times the edge has been accessed
//   - entityType: type of the target entity (for frequency normalization)
//   - typeAvgFrequency: average access count for entities of this type
//   - queryEmbedding: embedding vector of the current query (768-dim)
//   - entityEmbedding: embedding vector of the target entity (768-dim)
//   - currentTime: current timestamp for recency calculation
//
// Returns the computed edge weight combining recency, frequency, and relevance
func (ewc *EdgeWeightComputer) ComputeEdgeWeight(
	lastUpdated time.Time,
	accessCount int64,
	entityType string,
	typeAvgFrequency float64,
	queryEmbedding []float32,
	entityEmbedding []float32,
	currentTime time.Time,
) float64 {
	// Compute recency score with exponential decay
	recencyScore := ewc.computeRecencyScore(lastUpdated, currentTime)
	
	// Compute frequency score with entity type normalization
	frequencyScore := ewc.computeFrequencyScore(accessCount, typeAvgFrequency)
	
	// Compute semantic relevance score using cosine similarity
	relevanceScore := ewc.computeRelevanceScore(queryEmbedding, entityEmbedding)
	
	// Weighted combination
	weight := ewc.config.RecencyWeight*recencyScore +
		ewc.config.FrequencyWeight*frequencyScore +
		ewc.config.RelevanceWeight*relevanceScore
	
	return weight
}

// computeRecencyScore computes the recency component with exponential decay
// Formula: exp(-0.693 * days_since_update / half_life)
func (ewc *EdgeWeightComputer) computeRecencyScore(lastUpdated time.Time, currentTime time.Time) float64 {
	daysSinceUpdate := currentTime.Sub(lastUpdated).Hours() / 24.0
	
	// Exponential decay with half-life
	// ln(2) ≈ 0.693
	decayConstant := 0.693 / ewc.config.RecencyHalfLife
	recencyScore := math.Exp(-decayConstant * daysSinceUpdate)
	
	return recencyScore
}

// computeFrequencyScore computes the frequency component normalized by entity type
// Formula: min(access_count / type_avg_frequency, 2.0) / 2.0
func (ewc *EdgeWeightComputer) computeFrequencyScore(accessCount int64, typeAvgFrequency float64) float64 {
	if typeAvgFrequency == 0 {
		// Avoid division by zero - if no average, use raw count with cap
		return math.Min(float64(accessCount)/10.0, 2.0) / 2.0
	}
	
	normalizedFrequency := float64(accessCount) / typeAvgFrequency
	frequencyScore := math.Min(normalizedFrequency, 2.0) / 2.0
	
	return frequencyScore
}

// computeRelevanceScore computes semantic relevance using cosine similarity
// Formula: cosine_similarity(query_embedding, entity_embedding)
func (ewc *EdgeWeightComputer) computeRelevanceScore(queryEmbedding []float32, entityEmbedding []float32) float64 {
	if len(queryEmbedding) == 0 || len(entityEmbedding) == 0 {
		return 0.0
	}
	
	if len(queryEmbedding) != len(entityEmbedding) {
		return 0.0
	}
	
	return cosineSimilarity(queryEmbedding, entityEmbedding)
}

// cosineSimilarity computes the cosine similarity between two vectors
func cosineSimilarity(a []float32, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0.0
	}
	
	var dotProduct float64
	var normA float64
	var normB float64
	
	for i := 0; i < len(a); i++ {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	
	if normA == 0 || normB == 0 {
		return 0.0
	}
	
	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
