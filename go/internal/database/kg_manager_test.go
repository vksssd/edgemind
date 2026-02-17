package database

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setupTestKG(t *testing.T) (*KnowledgeGraphManager, func()) {
	t.Helper()
	
	// Create temporary database
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_kg.db")
	
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	
	kg := NewKnowledgeGraphManager(db)
	
	cleanup := func() {
		db.Close()
		os.RemoveAll(tmpDir)
	}
	
	return kg, cleanup
}

func TestCreateEntity(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	entity := &Entity{
		Type:      "person",
		Name:      "Alice",
		Embedding: []float32{0.1, 0.2, 0.3},
		Metadata: map[string]interface{}{
			"age": 30,
			"city": "Seattle",
		},
	}
	
	id, err := kg.CreateEntity(entity)
	if err != nil {
		t.Fatalf("failed to create entity: %v", err)
	}
	
	if id <= 0 {
		t.Errorf("expected positive ID, got %d", id)
	}
}

func TestGetEntity(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entity
	original := &Entity{
		Type:      "place",
		Name:      "Paris",
		Embedding: []float32{0.5, 0.6, 0.7},
		Metadata: map[string]interface{}{
			"country": "France",
		},
	}
	
	id, err := kg.CreateEntity(original)
	if err != nil {
		t.Fatalf("failed to create entity: %v", err)
	}
	
	// Retrieve entity
	retrieved, err := kg.GetEntity(id)
	if err != nil {
		t.Fatalf("failed to get entity: %v", err)
	}
	
	if retrieved.ID != id {
		t.Errorf("expected ID %d, got %d", id, retrieved.ID)
	}
	
	if retrieved.Type != original.Type {
		t.Errorf("expected type %s, got %s", original.Type, retrieved.Type)
	}
	
	if retrieved.Name != original.Name {
		t.Errorf("expected name %s, got %s", original.Name, retrieved.Name)
	}
	
	if len(retrieved.Embedding) != len(original.Embedding) {
		t.Errorf("expected embedding length %d, got %d", len(original.Embedding), len(retrieved.Embedding))
	}
	
	if retrieved.Metadata["country"] != "France" {
		t.Errorf("expected country France, got %v", retrieved.Metadata["country"])
	}
}

func TestGetEntityNotFound(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	_, err := kg.GetEntity(999)
	if err == nil {
		t.Error("expected error for non-existent entity")
	}
}

func TestUpdateEntity(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entity
	entity := &Entity{
		Type: "device",
		Name: "Light Bulb",
	}
	
	id, err := kg.CreateEntity(entity)
	if err != nil {
		t.Fatalf("failed to create entity: %v", err)
	}
	
	// Update entity
	entity.ID = id
	entity.Name = "Smart Light Bulb"
	entity.Metadata = map[string]interface{}{
		"status": "on",
	}
	
	err = kg.UpdateEntity(entity)
	if err != nil {
		t.Fatalf("failed to update entity: %v", err)
	}
	
	// Verify update
	retrieved, err := kg.GetEntity(id)
	if err != nil {
		t.Fatalf("failed to get entity: %v", err)
	}
	
	if retrieved.Name != "Smart Light Bulb" {
		t.Errorf("expected name 'Smart Light Bulb', got %s", retrieved.Name)
	}
	
	if retrieved.Metadata["status"] != "on" {
		t.Errorf("expected status 'on', got %v", retrieved.Metadata["status"])
	}
}

func TestDeleteEntity(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entity
	entity := &Entity{
		Type: "concept",
		Name: "Test",
	}
	
	id, err := kg.CreateEntity(entity)
	if err != nil {
		t.Fatalf("failed to create entity: %v", err)
	}
	
	// Delete entity
	err = kg.DeleteEntity(id)
	if err != nil {
		t.Fatalf("failed to delete entity: %v", err)
	}
	
	// Verify deletion
	_, err = kg.GetEntity(id)
	if err == nil {
		t.Error("expected error for deleted entity")
	}
}

func TestUpdateEntityAccess(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entity
	entity := &Entity{
		Type: "person",
		Name: "Bob",
	}
	
	id, err := kg.CreateEntity(entity)
	if err != nil {
		t.Fatalf("failed to create entity: %v", err)
	}
	
	// Get initial state
	initial, err := kg.GetEntity(id)
	if err != nil {
		t.Fatalf("failed to get entity: %v", err)
	}
	
	// Wait a bit to ensure time difference
	time.Sleep(1100 * time.Millisecond)
	
	// Update access
	err = kg.UpdateEntityAccess(id)
	if err != nil {
		t.Fatalf("failed to update entity access: %v", err)
	}
	
	// Verify update
	updated, err := kg.GetEntity(id)
	if err != nil {
		t.Fatalf("failed to get entity: %v", err)
	}
	
	if updated.AccessCount != initial.AccessCount+1 {
		t.Errorf("expected access count %d, got %d", initial.AccessCount+1, updated.AccessCount)
	}
	
	if !updated.LastAccessed.After(initial.LastAccessed) {
		t.Errorf("expected last accessed time to be updated: initial=%v, updated=%v", initial.LastAccessed, updated.LastAccessed)
	}
}

func TestCreateEdge(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entities
	entity1 := &Entity{Type: "person", Name: "Alice"}
	entity2 := &Entity{Type: "person", Name: "Bob"}
	
	id1, err := kg.CreateEntity(entity1)
	if err != nil {
		t.Fatalf("failed to create entity1: %v", err)
	}
	
	id2, err := kg.CreateEntity(entity2)
	if err != nil {
		t.Fatalf("failed to create entity2: %v", err)
	}
	
	// Create edge
	edge := &Edge{
		FromID:   id1,
		ToID:     id2,
		EdgeType: "knows",
		Weight:   0.8,
	}
	
	edgeID, err := kg.CreateEdge(edge)
	if err != nil {
		t.Fatalf("failed to create edge: %v", err)
	}
	
	if edgeID <= 0 {
		t.Errorf("expected positive edge ID, got %d", edgeID)
	}
}

func TestGetEdge(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entities and edge
	entity1 := &Entity{Type: "person", Name: "Alice"}
	entity2 := &Entity{Type: "person", Name: "Bob"}
	
	id1, _ := kg.CreateEntity(entity1)
	id2, _ := kg.CreateEntity(entity2)
	
	edge := &Edge{
		FromID:   id1,
		ToID:     id2,
		EdgeType: "related_to",
		Weight:   0.5,
	}
	
	edgeID, err := kg.CreateEdge(edge)
	if err != nil {
		t.Fatalf("failed to create edge: %v", err)
	}
	
	// Retrieve edge
	retrieved, err := kg.GetEdge(edgeID)
	if err != nil {
		t.Fatalf("failed to get edge: %v", err)
	}
	
	if retrieved.FromID != id1 {
		t.Errorf("expected from_id %d, got %d", id1, retrieved.FromID)
	}
	
	if retrieved.ToID != id2 {
		t.Errorf("expected to_id %d, got %d", id2, retrieved.ToID)
	}
	
	if retrieved.EdgeType != "related_to" {
		t.Errorf("expected edge_type 'related_to', got %s", retrieved.EdgeType)
	}
	
	if retrieved.Weight != 0.5 {
		t.Errorf("expected weight 0.5, got %f", retrieved.Weight)
	}
}

func TestGetEdgesByEntity(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entities
	entity1 := &Entity{Type: "person", Name: "Alice"}
	entity2 := &Entity{Type: "person", Name: "Bob"}
	entity3 := &Entity{Type: "person", Name: "Charlie"}
	
	id1, _ := kg.CreateEntity(entity1)
	id2, _ := kg.CreateEntity(entity2)
	id3, _ := kg.CreateEntity(entity3)
	
	// Create edges
	kg.CreateEdge(&Edge{FromID: id1, ToID: id2, EdgeType: "knows", Weight: 0.8})
	kg.CreateEdge(&Edge{FromID: id1, ToID: id3, EdgeType: "knows", Weight: 0.6})
	kg.CreateEdge(&Edge{FromID: id2, ToID: id3, EdgeType: "knows", Weight: 0.7})
	
	// Get edges for entity1
	edges, err := kg.GetEdgesByEntity(id1)
	if err != nil {
		t.Fatalf("failed to get edges: %v", err)
	}
	
	if len(edges) != 2 {
		t.Errorf("expected 2 edges, got %d", len(edges))
	}
	
	// Verify edges are sorted by weight (descending)
	if len(edges) >= 2 && edges[0].Weight < edges[1].Weight {
		t.Error("expected edges to be sorted by weight descending")
	}
}

func TestUpdateEdge(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entities and edge
	entity1 := &Entity{Type: "person", Name: "Alice"}
	entity2 := &Entity{Type: "person", Name: "Bob"}
	
	id1, _ := kg.CreateEntity(entity1)
	id2, _ := kg.CreateEntity(entity2)
	
	edge := &Edge{
		FromID:   id1,
		ToID:     id2,
		EdgeType: "knows",
		Weight:   0.5,
	}
	
	edgeID, err := kg.CreateEdge(edge)
	if err != nil {
		t.Fatalf("failed to create edge: %v", err)
	}
	
	// Update edge
	edge.ID = edgeID
	edge.Weight = 0.9
	edge.EdgeType = "friends"
	
	err = kg.UpdateEdge(edge)
	if err != nil {
		t.Fatalf("failed to update edge: %v", err)
	}
	
	// Verify update
	retrieved, err := kg.GetEdge(edgeID)
	if err != nil {
		t.Fatalf("failed to get edge: %v", err)
	}
	
	if retrieved.Weight != 0.9 {
		t.Errorf("expected weight 0.9, got %f", retrieved.Weight)
	}
	
	if retrieved.EdgeType != "friends" {
		t.Errorf("expected edge_type 'friends', got %s", retrieved.EdgeType)
	}
}

func TestUpdateEdgeWeight(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entities and edge
	entity1 := &Entity{Type: "person", Name: "Alice"}
	entity2 := &Entity{Type: "person", Name: "Bob"}
	
	id1, _ := kg.CreateEntity(entity1)
	id2, _ := kg.CreateEntity(entity2)
	
	edge := &Edge{
		FromID:   id1,
		ToID:     id2,
		EdgeType: "knows",
		Weight:   0.5,
	}
	
	edgeID, err := kg.CreateEdge(edge)
	if err != nil {
		t.Fatalf("failed to create edge: %v", err)
	}
	
	// Update weight
	err = kg.UpdateEdgeWeight(edgeID, 0.75)
	if err != nil {
		t.Fatalf("failed to update edge weight: %v", err)
	}
	
	// Verify update
	retrieved, err := kg.GetEdge(edgeID)
	if err != nil {
		t.Fatalf("failed to get edge: %v", err)
	}
	
	if retrieved.Weight != 0.75 {
		t.Errorf("expected weight 0.75, got %f", retrieved.Weight)
	}
}

func TestIncrementEdgeWeight(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entities and edge
	entity1 := &Entity{Type: "person", Name: "Alice"}
	entity2 := &Entity{Type: "person", Name: "Bob"}
	
	id1, _ := kg.CreateEntity(entity1)
	id2, _ := kg.CreateEntity(entity2)
	
	edge := &Edge{
		FromID:   id1,
		ToID:     id2,
		EdgeType: "references",
		Weight:   0.5,
	}
	
	edgeID, err := kg.CreateEdge(edge)
	if err != nil {
		t.Fatalf("failed to create edge: %v", err)
	}
	
	// Increment weight by 0.1
	err = kg.IncrementEdgeWeight(edgeID, 0.1, 1.0)
	if err != nil {
		t.Fatalf("failed to increment edge weight: %v", err)
	}
	
	// Verify increment
	retrieved, err := kg.GetEdge(edgeID)
	if err != nil {
		t.Fatalf("failed to get edge: %v", err)
	}
	
	expected := 0.6
	if retrieved.Weight < expected-0.001 || retrieved.Weight > expected+0.001 {
		t.Errorf("expected weight ~%f, got %f", expected, retrieved.Weight)
	}
	
	// Increment multiple times to test cap
	for i := 0; i < 10; i++ {
		kg.IncrementEdgeWeight(edgeID, 0.1, 1.0)
	}
	
	// Verify cap at 1.0
	retrieved, err = kg.GetEdge(edgeID)
	if err != nil {
		t.Fatalf("failed to get edge: %v", err)
	}
	
	if retrieved.Weight > 1.0 {
		t.Errorf("expected weight capped at 1.0, got %f", retrieved.Weight)
	}
}

func TestDeleteEdge(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entities and edge
	entity1 := &Entity{Type: "person", Name: "Alice"}
	entity2 := &Entity{Type: "person", Name: "Bob"}
	
	id1, _ := kg.CreateEntity(entity1)
	id2, _ := kg.CreateEntity(entity2)
	
	edge := &Edge{
		FromID:   id1,
		ToID:     id2,
		EdgeType: "knows",
		Weight:   0.5,
	}
	
	edgeID, err := kg.CreateEdge(edge)
	if err != nil {
		t.Fatalf("failed to create edge: %v", err)
	}
	
	// Delete edge
	err = kg.DeleteEdge(edgeID)
	if err != nil {
		t.Fatalf("failed to delete edge: %v", err)
	}
	
	// Verify deletion
	_, err = kg.GetEdge(edgeID)
	if err == nil {
		t.Error("expected error for deleted edge")
	}
}

func TestTransaction(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Begin transaction
	tx, err := kg.BeginTx()
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}
	
	// Create entities within transaction
	entity1 := &Entity{Type: "person", Name: "Alice"}
	entity2 := &Entity{Type: "person", Name: "Bob"}
	
	id1, err := tx.CreateEntity(entity1)
	if err != nil {
		tx.Rollback()
		t.Fatalf("failed to create entity1: %v", err)
	}
	
	id2, err := tx.CreateEntity(entity2)
	if err != nil {
		tx.Rollback()
		t.Fatalf("failed to create entity2: %v", err)
	}
	
	// Create edge within transaction
	edge := &Edge{
		FromID:   id1,
		ToID:     id2,
		EdgeType: "knows",
		Weight:   0.7,
	}
	
	edgeID, err := tx.CreateEdge(edge)
	if err != nil {
		tx.Rollback()
		t.Fatalf("failed to create edge: %v", err)
	}
	
	// Commit transaction
	err = tx.Commit()
	if err != nil {
		t.Fatalf("failed to commit transaction: %v", err)
	}
	
	// Verify entities and edge exist
	_, err = kg.GetEntity(id1)
	if err != nil {
		t.Errorf("entity1 not found after commit: %v", err)
	}
	
	_, err = kg.GetEntity(id2)
	if err != nil {
		t.Errorf("entity2 not found after commit: %v", err)
	}
	
	_, err = kg.GetEdge(edgeID)
	if err != nil {
		t.Errorf("edge not found after commit: %v", err)
	}
}

func TestTransactionRollback(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Begin transaction
	tx, err := kg.BeginTx()
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}
	
	// Create entity within transaction
	entity := &Entity{Type: "person", Name: "Alice"}
	
	id, err := tx.CreateEntity(entity)
	if err != nil {
		tx.Rollback()
		t.Fatalf("failed to create entity: %v", err)
	}
	
	// Rollback transaction
	err = tx.Rollback()
	if err != nil {
		t.Fatalf("failed to rollback transaction: %v", err)
	}
	
	// Verify entity does not exist
	_, err = kg.GetEntity(id)
	if err == nil {
		t.Error("expected entity to not exist after rollback")
	}
}

func TestTransactionAtomicity(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create first entity outside transaction
	entity1 := &Entity{Type: "person", Name: "Alice"}
	id1, err := kg.CreateEntity(entity1)
	if err != nil {
		t.Fatalf("failed to create entity1: %v", err)
	}
	
	// Begin transaction
	tx, err := kg.BeginTx()
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}
	
	// Create second entity
	entity2 := &Entity{Type: "person", Name: "Bob"}
	id2, err := tx.CreateEntity(entity2)
	if err != nil {
		tx.Rollback()
		t.Fatalf("failed to create entity2: %v", err)
	}
	
	// Create edge
	edge := &Edge{
		FromID:   id1,
		ToID:     id2,
		EdgeType: "knows",
		Weight:   0.5,
	}
	
	edgeID, err := tx.CreateEdge(edge)
	if err != nil {
		tx.Rollback()
		t.Fatalf("failed to create edge: %v", err)
	}
	
	// Update edge weight
	err = tx.UpdateEdgeWeight(edgeID, 0.8)
	if err != nil {
		tx.Rollback()
		t.Fatalf("failed to update edge weight: %v", err)
	}
	
	// Commit
	err = tx.Commit()
	if err != nil {
		t.Fatalf("failed to commit transaction: %v", err)
	}
	
	// Verify all operations succeeded
	_, err = kg.GetEntity(id2)
	if err != nil {
		t.Errorf("entity2 not found: %v", err)
	}
	
	retrievedEdge, err := kg.GetEdge(edgeID)
	if err != nil {
		t.Errorf("edge not found: %v", err)
	}
	
	if retrievedEdge.Weight != 0.8 {
		t.Errorf("expected weight 0.8, got %f", retrievedEdge.Weight)
	}
}

func TestEmbeddingSerialization(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entity with embedding
	original := []float32{0.1, 0.2, 0.3, 0.4, 0.5, -0.1, -0.2, 0.0}
	entity := &Entity{
		Type:      "test",
		Name:      "Embedding Test",
		Embedding: original,
	}
	
	id, err := kg.CreateEntity(entity)
	if err != nil {
		t.Fatalf("failed to create entity: %v", err)
	}
	
	// Retrieve and verify embedding
	retrieved, err := kg.GetEntity(id)
	if err != nil {
		t.Fatalf("failed to get entity: %v", err)
	}
	
	if len(retrieved.Embedding) != len(original) {
		t.Fatalf("expected embedding length %d, got %d", len(original), len(retrieved.Embedding))
	}
	
	for i := range original {
		if retrieved.Embedding[i] != original[i] {
			t.Errorf("embedding mismatch at index %d: expected %f, got %f", i, original[i], retrieved.Embedding[i])
		}
	}
}

func TestKGCascadeDelete(t *testing.T) {
	kg, cleanup := setupTestKG(t)
	defer cleanup()
	
	// Create entities and edge
	entity1 := &Entity{Type: "person", Name: "Alice"}
	entity2 := &Entity{Type: "person", Name: "Bob"}
	
	id1, _ := kg.CreateEntity(entity1)
	id2, _ := kg.CreateEntity(entity2)
	
	edge := &Edge{
		FromID:   id1,
		ToID:     id2,
		EdgeType: "knows",
		Weight:   0.5,
	}
	
	edgeID, _ := kg.CreateEdge(edge)
	
	// Delete entity1 (should cascade delete edge)
	err := kg.DeleteEntity(id1)
	if err != nil {
		t.Fatalf("failed to delete entity: %v", err)
	}
	
	// Verify edge is also deleted
	_, err = kg.GetEdge(edgeID)
	if err == nil {
		t.Error("expected edge to be deleted via cascade")
	}
}
