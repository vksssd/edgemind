package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
	"unsafe"
)

// KnowledgeGraphManager manages knowledge graph operations with connection pooling
type KnowledgeGraphManager struct {
	db *DB
}

// NewKnowledgeGraphManager creates a new knowledge graph manager
func NewKnowledgeGraphManager(db *DB) *KnowledgeGraphManager {
	return &KnowledgeGraphManager{
		db: db,
	}
}

// Entity represents a node in the knowledge graph
type Entity struct {
	ID           int64
	Type         string
	Name         string
	Embedding    []float32
	CreatedAt    time.Time
	LastAccessed time.Time
	AccessCount  int64
	Metadata     map[string]interface{}
}

// Edge represents a relationship between entities
type Edge struct {
	ID          int64
	FromID      int64
	ToID        int64
	EdgeType    string
	Weight      float64
	LastUpdated time.Time
	AccessCount int64
}

// CreateEntity creates a new entity in the knowledge graph
func (kg *KnowledgeGraphManager) CreateEntity(entity *Entity) (int64, error) {
	now := time.Now().Unix()
	
	// Serialize metadata to JSON
	var metadataJSON []byte
	var err error
	if entity.Metadata != nil {
		metadataJSON, err = json.Marshal(entity.Metadata)
		if err != nil {
			return 0, fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}
	
	// Serialize embedding to bytes
	var embeddingBytes []byte
	if entity.Embedding != nil {
		embeddingBytes = serializeEmbedding(entity.Embedding)
	}
	
	result, err := kg.db.conn.Exec(`
		INSERT INTO entities (type, name, embedding, created_at, last_accessed, access_count, metadata)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, entity.Type, entity.Name, embeddingBytes, now, now, 0, metadataJSON)
	
	if err != nil {
		return 0, fmt.Errorf("failed to create entity: %w", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get entity ID: %w", err)
	}
	
	return id, nil
}

// GetEntity retrieves an entity by ID
func (kg *KnowledgeGraphManager) GetEntity(id int64) (*Entity, error) {
	var entity Entity
	var embeddingBytes []byte
	var metadataJSON []byte
	var createdAt, lastAccessed int64
	
	err := kg.db.conn.QueryRow(`
		SELECT id, type, name, embedding, created_at, last_accessed, access_count, metadata
		FROM entities
		WHERE id = ?
	`, id).Scan(&entity.ID, &entity.Type, &entity.Name, &embeddingBytes, &createdAt, &lastAccessed, &entity.AccessCount, &metadataJSON)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("entity not found: %d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get entity: %w", err)
	}
	
	// Deserialize embedding
	if embeddingBytes != nil {
		entity.Embedding = deserializeEmbedding(embeddingBytes)
	}
	
	// Deserialize metadata
	if metadataJSON != nil {
		if err := json.Unmarshal(metadataJSON, &entity.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}
	
	entity.CreatedAt = time.Unix(createdAt, 0)
	entity.LastAccessed = time.Unix(lastAccessed, 0)
	
	return &entity, nil
}

// UpdateEntity updates an existing entity
func (kg *KnowledgeGraphManager) UpdateEntity(entity *Entity) error {
	// Serialize metadata to JSON
	var metadataJSON []byte
	var err error
	if entity.Metadata != nil {
		metadataJSON, err = json.Marshal(entity.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}
	
	// Serialize embedding to bytes
	var embeddingBytes []byte
	if entity.Embedding != nil {
		embeddingBytes = serializeEmbedding(entity.Embedding)
	}
	
	result, err := kg.db.conn.Exec(`
		UPDATE entities
		SET type = ?, name = ?, embedding = ?, metadata = ?
		WHERE id = ?
	`, entity.Type, entity.Name, embeddingBytes, metadataJSON, entity.ID)
	
	if err != nil {
		return fmt.Errorf("failed to update entity: %w", err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rows == 0 {
		return fmt.Errorf("entity not found: %d", entity.ID)
	}
	
	return nil
}

// DeleteEntity deletes an entity by ID
func (kg *KnowledgeGraphManager) DeleteEntity(id int64) error {
	result, err := kg.db.conn.Exec("DELETE FROM entities WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete entity: %w", err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rows == 0 {
		return fmt.Errorf("entity not found: %d", id)
	}
	
	return nil
}

// UpdateEntityAccess updates the last accessed time and increments access count
func (kg *KnowledgeGraphManager) UpdateEntityAccess(id int64) error {
	now := time.Now().Unix()
	
	result, err := kg.db.conn.Exec(`
		UPDATE entities
		SET last_accessed = ?, access_count = access_count + 1
		WHERE id = ?
	`, now, id)
	
	if err != nil {
		return fmt.Errorf("failed to update entity access: %w", err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rows == 0 {
		return fmt.Errorf("entity not found: %d", id)
	}
	
	return nil
}

// CreateEdge creates a new edge between entities
func (kg *KnowledgeGraphManager) CreateEdge(edge *Edge) (int64, error) {
	now := time.Now().Unix()
	
	result, err := kg.db.conn.Exec(`
		INSERT INTO edges (from_id, to_id, edge_type, weight, last_updated, access_count)
		VALUES (?, ?, ?, ?, ?, ?)
	`, edge.FromID, edge.ToID, edge.EdgeType, edge.Weight, now, 0)
	
	if err != nil {
		return 0, fmt.Errorf("failed to create edge: %w", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get edge ID: %w", err)
	}
	
	return id, nil
}

// GetEdge retrieves an edge by ID
func (kg *KnowledgeGraphManager) GetEdge(id int64) (*Edge, error) {
	var edge Edge
	var lastUpdated int64
	
	err := kg.db.conn.QueryRow(`
		SELECT id, from_id, to_id, edge_type, weight, last_updated, access_count
		FROM edges
		WHERE id = ?
	`, id).Scan(&edge.ID, &edge.FromID, &edge.ToID, &edge.EdgeType, &edge.Weight, &lastUpdated, &edge.AccessCount)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("edge not found: %d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get edge: %w", err)
	}
	
	edge.LastUpdated = time.Unix(lastUpdated, 0)
	
	return &edge, nil
}

// GetEdgesByEntity retrieves all edges connected to an entity
func (kg *KnowledgeGraphManager) GetEdgesByEntity(entityID int64) ([]*Edge, error) {
	rows, err := kg.db.conn.Query(`
		SELECT id, from_id, to_id, edge_type, weight, last_updated, access_count
		FROM edges
		WHERE from_id = ? OR to_id = ?
		ORDER BY weight DESC
	`, entityID, entityID)
	
	if err != nil {
		return nil, fmt.Errorf("failed to get edges: %w", err)
	}
	defer rows.Close()
	
	var edges []*Edge
	for rows.Next() {
		var edge Edge
		var lastUpdated int64
		
		err := rows.Scan(&edge.ID, &edge.FromID, &edge.ToID, &edge.EdgeType, &edge.Weight, &lastUpdated, &edge.AccessCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan edge: %w", err)
		}
		
		edge.LastUpdated = time.Unix(lastUpdated, 0)
		edges = append(edges, &edge)
	}
	
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating edges: %w", err)
	}
	
	return edges, nil
}

// UpdateEdge updates an existing edge
func (kg *KnowledgeGraphManager) UpdateEdge(edge *Edge) error {
	now := time.Now().Unix()
	
	result, err := kg.db.conn.Exec(`
		UPDATE edges
		SET from_id = ?, to_id = ?, edge_type = ?, weight = ?, last_updated = ?
		WHERE id = ?
	`, edge.FromID, edge.ToID, edge.EdgeType, edge.Weight, now, edge.ID)
	
	if err != nil {
		return fmt.Errorf("failed to update edge: %w", err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rows == 0 {
		return fmt.Errorf("edge not found: %d", edge.ID)
	}
	
	return nil
}

// UpdateEdgeWeight updates the weight of an edge
func (kg *KnowledgeGraphManager) UpdateEdgeWeight(id int64, weight float64) error {
	now := time.Now().Unix()
	
	result, err := kg.db.conn.Exec(`
		UPDATE edges
		SET weight = ?, last_updated = ?
		WHERE id = ?
	`, weight, now, id)
	
	if err != nil {
		return fmt.Errorf("failed to update edge weight: %w", err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rows == 0 {
		return fmt.Errorf("edge not found: %d", id)
	}
	
	return nil
}

// IncrementEdgeWeight increments the weight of an edge by a delta, capped at max
func (kg *KnowledgeGraphManager) IncrementEdgeWeight(id int64, delta float64, max float64) error {
	now := time.Now().Unix()
	
	result, err := kg.db.conn.Exec(`
		UPDATE edges
		SET weight = MIN(weight + ?, ?), last_updated = ?, access_count = access_count + 1
		WHERE id = ?
	`, delta, max, now, id)
	
	if err != nil {
		return fmt.Errorf("failed to increment edge weight: %w", err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rows == 0 {
		return fmt.Errorf("edge not found: %d", id)
	}
	
	return nil
}

// DeleteEdge deletes an edge by ID
func (kg *KnowledgeGraphManager) DeleteEdge(id int64) error {
	result, err := kg.db.conn.Exec("DELETE FROM edges WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete edge: %w", err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rows == 0 {
		return fmt.Errorf("edge not found: %d", id)
	}
	
	return nil
}

// BeginTx starts a new transaction
func (kg *KnowledgeGraphManager) BeginTx() (*KGTransaction, error) {
	tx, err := kg.db.conn.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	
	return &KGTransaction{
		tx: tx,
		kg: kg,
	}, nil
}

// KGTransaction wraps a database transaction for atomic operations
type KGTransaction struct {
	tx *sql.Tx
	kg *KnowledgeGraphManager
}

// Commit commits the transaction
func (tx *KGTransaction) Commit() error {
	if err := tx.tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

// Rollback rolls back the transaction
func (tx *KGTransaction) Rollback() error {
	if err := tx.tx.Rollback(); err != nil {
		return fmt.Errorf("failed to rollback transaction: %w", err)
	}
	return nil
}

// CreateEntity creates a new entity within the transaction
func (tx *KGTransaction) CreateEntity(entity *Entity) (int64, error) {
	now := time.Now().Unix()
	
	var metadataJSON []byte
	var err error
	if entity.Metadata != nil {
		metadataJSON, err = json.Marshal(entity.Metadata)
		if err != nil {
			return 0, fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}
	
	var embeddingBytes []byte
	if entity.Embedding != nil {
		embeddingBytes = serializeEmbedding(entity.Embedding)
	}
	
	result, err := tx.tx.Exec(`
		INSERT INTO entities (type, name, embedding, created_at, last_accessed, access_count, metadata)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, entity.Type, entity.Name, embeddingBytes, now, now, 0, metadataJSON)
	
	if err != nil {
		return 0, fmt.Errorf("failed to create entity: %w", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get entity ID: %w", err)
	}
	
	return id, nil
}

// CreateEdge creates a new edge within the transaction
func (tx *KGTransaction) CreateEdge(edge *Edge) (int64, error) {
	now := time.Now().Unix()
	
	result, err := tx.tx.Exec(`
		INSERT INTO edges (from_id, to_id, edge_type, weight, last_updated, access_count)
		VALUES (?, ?, ?, ?, ?, ?)
	`, edge.FromID, edge.ToID, edge.EdgeType, edge.Weight, now, 0)
	
	if err != nil {
		return 0, fmt.Errorf("failed to create edge: %w", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get edge ID: %w", err)
	}
	
	return id, nil
}

// UpdateEdgeWeight updates the weight of an edge within the transaction
func (tx *KGTransaction) UpdateEdgeWeight(id int64, weight float64) error {
	now := time.Now().Unix()
	
	result, err := tx.tx.Exec(`
		UPDATE edges
		SET weight = ?, last_updated = ?
		WHERE id = ?
	`, weight, now, id)
	
	if err != nil {
		return fmt.Errorf("failed to update edge weight: %w", err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rows == 0 {
		return fmt.Errorf("edge not found: %d", id)
	}
	
	return nil
}

// DeleteEntity deletes an entity within the transaction
func (tx *KGTransaction) DeleteEntity(id int64) error {
	result, err := tx.tx.Exec("DELETE FROM entities WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete entity: %w", err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rows == 0 {
		return fmt.Errorf("entity not found: %d", id)
	}
	
	return nil
}

// DeleteEdge deletes an edge within the transaction
func (tx *KGTransaction) DeleteEdge(id int64) error {
	result, err := tx.tx.Exec("DELETE FROM edges WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete edge: %w", err)
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rows == 0 {
		return fmt.Errorf("edge not found: %d", id)
	}
	
	return nil
}

// Helper functions for embedding serialization

func serializeEmbedding(embedding []float32) []byte {
	bytes := make([]byte, len(embedding)*4)
	for i, v := range embedding {
		bits := uint32(0)
		if v != 0 {
			// Simple float32 to bytes conversion
			bits = *(*uint32)(unsafe.Pointer(&v))
		}
		bytes[i*4] = byte(bits)
		bytes[i*4+1] = byte(bits >> 8)
		bytes[i*4+2] = byte(bits >> 16)
		bytes[i*4+3] = byte(bits >> 24)
	}
	return bytes
}

func deserializeEmbedding(bytes []byte) []float32 {
	if len(bytes)%4 != 0 {
		return nil
	}
	
	embedding := make([]float32, len(bytes)/4)
	for i := 0; i < len(embedding); i++ {
		bits := uint32(bytes[i*4]) |
			uint32(bytes[i*4+1])<<8 |
			uint32(bytes[i*4+2])<<16 |
			uint32(bytes[i*4+3])<<24
		embedding[i] = *(*float32)(unsafe.Pointer(&bits))
	}
	return embedding
}
