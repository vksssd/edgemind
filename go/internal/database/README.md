# Database Package

This package implements the SQLite database schema and migrations for the EdgeMind Knowledge Graph.

## Schema Overview

The database consists of the following tables:

### Core Tables

- **entities**: Nodes in the knowledge graph representing people, places, devices, concepts
- **edges**: Weighted relationships between entities with dynamic edge weighting
- **conversations**: User conversation history with summary embeddings
- **facts**: Structured knowledge triples (subject-predicate-object)
- **query_patterns**: Query sequence patterns for predictive pre-computation

### Schema Versioning

- **schema_version**: Tracks applied migrations for schema evolution

## Features

### Schema Management

- **Automatic migrations**: Schema is automatically migrated to the latest version on database open
- **Version tracking**: Each migration is tracked with version number and timestamp
- **Rollback support**: Migrations can be rolled back if needed
- **Integrity checking**: Built-in database integrity validation

### Performance Optimizations

- **Indexes**: Strategic indexes on frequently queried columns
  - Entity name, type, and last_accessed
  - Edge from_id, to_id, and weight
  - Conversation user_id and timestamp
  - Fact subject_id and predicate
  - Query pattern transitions (unique index)

- **Foreign keys**: Enabled with CASCADE DELETE for referential integrity
- **WAL mode**: Write-Ahead Logging for better concurrency
- **Connection pooling**: Configured with max 10 open, 5 idle connections

### Data Integrity

- **Foreign key constraints**: Ensure referential integrity between tables
- **Cascade deletes**: Automatically clean up related records
- **Unique constraints**: Prevent duplicate query patterns
- **Default values**: Sensible defaults for weights and counts

## Usage

### Opening a Database

```go
import "github.com/edgemind/go/internal/database"

// Open database (creates if doesn't exist, applies migrations)
db, err := database.Open("/var/lib/edgemind/knowledge.db")
if err != nil {
    log.Fatal(err)
}
defer db.Close()

// Get underlying sql.DB for queries
conn := db.Conn()
```

### Checking Integrity

```go
if err := db.CheckIntegrity(); err != nil {
    log.Printf("Database integrity check failed: %v", err)
}
```

### Creating Backups

```go
backupPath := "/var/backups/edgemind/knowledge-backup.db"
if err := db.Backup(backupPath); err != nil {
    log.Printf("Failed to create backup: %v", err)
}
```

### Optimizing Query Performance

```go
// Run ANALYZE to update query planner statistics
if err := db.Optimize(); err != nil {
    log.Printf("Failed to optimize database: %v", err)
}
```

## Schema Details

### Entities Table

Stores nodes in the knowledge graph with 768-dimensional embeddings from DistilBERT.

```sql
CREATE TABLE entities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type TEXT NOT NULL,              -- 'person', 'place', 'device', 'concept'
    name TEXT NOT NULL,
    embedding BLOB,                  -- 768-dim float32 array
    created_at INTEGER NOT NULL,     -- Unix timestamp
    last_accessed INTEGER NOT NULL,  -- Unix timestamp
    access_count INTEGER DEFAULT 0,
    metadata TEXT                    -- JSON blob for extensibility
)
```

### Edges Table

Stores weighted relationships between entities. Weights are dynamically computed based on recency, frequency, and semantic relevance.

```sql
CREATE TABLE edges (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    from_id INTEGER NOT NULL,
    to_id INTEGER NOT NULL,
    edge_type TEXT NOT NULL,         -- 'references', 'related_to', 'contains'
    weight REAL DEFAULT 0.5,         -- Dynamic weight (0.0 to 1.0)
    last_updated INTEGER NOT NULL,   -- Unix timestamp
    access_count INTEGER DEFAULT 0,
    FOREIGN KEY (from_id) REFERENCES entities(id) ON DELETE CASCADE,
    FOREIGN KEY (to_id) REFERENCES entities(id) ON DELETE CASCADE
)
```

### Conversations Table

Stores conversation history with summary embeddings for context retrieval.

```sql
CREATE TABLE conversations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id TEXT NOT NULL,
    timestamp INTEGER NOT NULL,      -- Unix timestamp
    summary TEXT,
    summary_embedding BLOB           -- 768-dim float32 array
)
```

### Facts Table

Stores structured knowledge as subject-predicate-object triples.

```sql
CREATE TABLE facts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    subject_id INTEGER NOT NULL,
    predicate TEXT NOT NULL,         -- e.g., 'likes', 'located_in', 'owns'
    object_id INTEGER,               -- Reference to entity (if object is entity)
    object_literal TEXT,             -- Literal value (if object is not entity)
    confidence REAL DEFAULT 1.0,     -- Confidence score (0.0 to 1.0)
    source TEXT,                     -- 'user', 'inferred', 'external'
    created_at INTEGER NOT NULL,     -- Unix timestamp
    FOREIGN KEY (subject_id) REFERENCES entities(id) ON DELETE CASCADE,
    FOREIGN KEY (object_id) REFERENCES entities(id) ON DELETE CASCADE
)
```

### Query Patterns Table

Stores query sequence patterns for predictive pre-computation.

```sql
CREATE TABLE query_patterns (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    intent TEXT NOT NULL,            -- Current query intent
    next_intent TEXT NOT NULL,       -- Next query intent
    count INTEGER DEFAULT 1,         -- Number of times observed
    probability REAL,                -- Transition probability
    last_seen INTEGER NOT NULL       -- Unix timestamp
)
```

## Migrations

Migrations are applied automatically when opening the database. Each migration is tracked in the `schema_version` table.

### Current Schema Version: 1

- Initial schema with all core tables
- Indexes for performance
- Foreign key constraints

### Adding New Migrations

To add a new migration:

1. Add a new `Migration` struct to `AllMigrations` in `migrations.go`
2. Increment `CurrentSchemaVersion` in `schema.go`
3. Provide both `Up` and `Down` SQL statements
4. Test thoroughly before deploying

Example:

```go
{
    Version:     2,
    Description: "Add entity tags",
    Up: []string{
        "ALTER TABLE entities ADD COLUMN tags TEXT",
        "CREATE INDEX idx_entities_tags ON entities(tags)",
    },
    Down: []string{
        "DROP INDEX idx_entities_tags",
        "ALTER TABLE entities DROP COLUMN tags",
    },
}
```

## Testing

Run tests with:

```bash
cd go/internal/database
go test -v
```

Tests cover:
- Database creation and initialization
- Schema and index creation
- Foreign key enforcement
- WAL mode configuration
- Integrity checking
- Backup and restore
- Migration idempotency
- Cascade deletes

## Requirements Validation

This implementation satisfies the following requirements:

- **Requirement 3.1**: Entity resolution using Knowledge_Graph
- **Requirement 3.7**: Graph persistence within 100ms (WAL mode + indexes)
- **Requirement 5.1**: Entity extraction and storage with embeddings

## Performance Considerations

### Persistence Latency (Requirement 3.7)

The design ensures <100ms persistence through:
- WAL mode for concurrent writes
- Strategic indexes on frequently queried columns
- Connection pooling to avoid connection overhead
- Prepared statements (to be used by KnowledgeGraphManager)

### Memory Efficiency

- Embeddings stored as BLOBs (efficient binary storage)
- Indexes only on necessary columns
- Connection pool limits prevent excessive memory usage

### Query Performance

- Indexes on all foreign keys
- Composite unique index on query patterns
- Descending index on edge weights for efficient top-K queries
- Timestamp indexes for temporal queries
