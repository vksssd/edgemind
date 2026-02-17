# Knowledge Graph Manager

The Knowledge Graph Manager provides a high-level API for managing entities and edges in the EdgeMind knowledge graph. It implements the requirements specified in the design document with connection pooling, CRUD operations, and transaction support.

## Features

### Connection Pooling
- Utilizes the underlying `DB` connection pool (max 10 open connections, 5 idle)
- Efficient concurrent access to the knowledge graph
- Automatic connection management

### Entity Operations
- **Create**: Add new entities with type, name, embeddings, and metadata
- **Read**: Retrieve entities by ID with full deserialization
- **Update**: Modify entity properties
- **Delete**: Remove entities (cascades to related edges)
- **Access Tracking**: Update last accessed time and increment access count

### Edge Operations
- **Create**: Add weighted relationships between entities
- **Read**: Retrieve edges by ID or by connected entity
- **Update**: Modify edge properties including weight
- **Delete**: Remove edges
- **Weight Management**: 
  - Direct weight updates
  - Incremental weight updates with configurable cap (for Requirement 5.6)
  - Automatic timestamp updates on weight changes

### Transaction Support
- **Atomic Operations**: Group multiple operations in a single transaction
- **Rollback**: Automatic rollback on errors
- **Commit**: Persist all changes atomically
- Supports entity and edge operations within transactions

## Usage Examples

### Basic Entity Operations

```go
// Create a knowledge graph manager
db, _ := database.Open("/path/to/knowledge.db")
kg := database.NewKnowledgeGraphManager(db)

// Create an entity
entity := &database.Entity{
    Type: "person",
    Name: "Alice",
    Embedding: []float32{0.1, 0.2, 0.3},
    Metadata: map[string]interface{}{
        "age": 30,
        "city": "Seattle",
    },
}
id, err := kg.CreateEntity(entity)

// Retrieve an entity
retrieved, err := kg.GetEntity(id)

// Update entity access (for tracking)
err = kg.UpdateEntityAccess(id)

// Update entity
entity.ID = id
entity.Name = "Alice Smith"
err = kg.UpdateEntity(entity)

// Delete entity
err = kg.DeleteEntity(id)
```

### Edge Operations

```go
// Create entities
alice := &database.Entity{Type: "person", Name: "Alice"}
bob := &database.Entity{Type: "person", Name: "Bob"}

aliceID, _ := kg.CreateEntity(alice)
bobID, _ := kg.CreateEntity(bob)

// Create an edge
edge := &database.Edge{
    FromID:   aliceID,
    ToID:     bobID,
    EdgeType: "knows",
    Weight:   0.5,
}
edgeID, err := kg.CreateEdge(edge)

// Update edge weight
err = kg.UpdateEdgeWeight(edgeID, 0.8)

// Increment edge weight (Requirement 5.6: increment by 0.1, cap at 1.0)
err = kg.IncrementEdgeWeight(edgeID, 0.1, 1.0)

// Get all edges for an entity
edges, err := kg.GetEdgesByEntity(aliceID)

// Delete edge
err = kg.DeleteEdge(edgeID)
```

### Transaction Operations

```go
// Begin transaction
tx, err := kg.BeginTx()
if err != nil {
    return err
}

// Create entities within transaction
entity1 := &database.Entity{Type: "person", Name: "Alice"}
entity2 := &database.Entity{Type: "person", Name: "Bob"}

id1, err := tx.CreateEntity(entity1)
if err != nil {
    tx.Rollback()
    return err
}

id2, err := tx.CreateEntity(entity2)
if err != nil {
    tx.Rollback()
    return err
}

// Create edge within transaction
edge := &database.Edge{
    FromID:   id1,
    ToID:     id2,
    EdgeType: "knows",
    Weight:   0.7,
}

edgeID, err := tx.CreateEdge(edge)
if err != nil {
    tx.Rollback()
    return err
}

// Update edge weight within transaction
err = tx.UpdateEdgeWeight(edgeID, 0.9)
if err != nil {
    tx.Rollback()
    return err
}

// Commit all changes atomically
err = tx.Commit()
```

## Data Types

### Entity
```go
type Entity struct {
    ID           int64                  // Auto-generated
    Type         string                 // Entity type (person, place, device, concept)
    Name         string                 // Entity name
    Embedding    []float32              // 768-dim embedding vector
    CreatedAt    time.Time              // Creation timestamp
    LastAccessed time.Time              // Last access timestamp
    AccessCount  int64                  // Number of accesses
    Metadata     map[string]interface{} // Flexible metadata
}
```

### Edge
```go
type Edge struct {
    ID          int64     // Auto-generated
    FromID      int64     // Source entity ID
    ToID        int64     // Target entity ID
    EdgeType    string    // Edge type (knows, related_to, references, etc.)
    Weight      float64   // Edge weight (0.0 to 1.0)
    LastUpdated time.Time // Last update timestamp
    AccessCount int64     // Number of accesses
}
```

## Requirements Mapping

This implementation satisfies the following requirements:

- **Requirement 3.1**: Entity resolution using Knowledge_Graph
- **Requirement 3.7**: Graph persistence within 100ms (SQLite with WAL mode)
- **Requirement 5.2**: Entity CRUD operations with fuzzy matching support
- **Requirement 5.5**: Entity node creation with initial edge weights
- **Requirement 5.6**: Edge weight increment by 0.1 per reference, capped at 1.0

## Implementation Details

### Embedding Serialization
- Embeddings are stored as binary blobs in SQLite
- Float32 arrays are serialized to bytes for efficient storage
- Automatic serialization/deserialization on read/write

### Metadata Storage
- Metadata is stored as JSON in SQLite
- Supports arbitrary key-value pairs
- Automatic JSON marshaling/unmarshaling

### Connection Pooling
- Leverages the underlying `DB` connection pool
- Configured for 10 max open connections, 5 idle connections
- Suitable for concurrent access patterns

### Foreign Key Constraints
- Edges reference entities with CASCADE DELETE
- Deleting an entity automatically deletes connected edges
- Maintains referential integrity

### Performance Optimizations
- Indexes on entity name, type, and last_accessed
- Indexes on edge from_id, to_id, and weight
- WAL mode for better concurrent read/write performance
- Prepared statement reuse via connection pool

## Testing

Comprehensive test coverage includes:
- Entity CRUD operations
- Edge CRUD operations
- Weight update operations (direct and incremental)
- Transaction commit and rollback
- Atomicity guarantees
- Embedding serialization
- Cascade delete behavior
- Error handling

Run tests:
```bash
cd go
go test -v ./internal/database/... -run "^Test(Create|Get|Update|Delete|Increment|Transaction|Embedding|KGCascade)"
```

## Thread Safety

The Knowledge Graph Manager is thread-safe:
- Uses the underlying SQLite connection pool
- SQLite handles concurrent access with WAL mode
- Transactions provide isolation for atomic operations
- No shared mutable state in the manager itself
