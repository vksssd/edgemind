package database

// Schema defines the SQLite database schema for the Knowledge Graph.
// This implements the schema specified in the design document with:
// - Entities: nodes in the knowledge graph with embeddings
// - Edges: weighted relationships between entities
// - Conversations: user conversation history with summaries
// - Facts: structured knowledge triples
// - Query patterns: for predictive pre-computation

const (
	// CurrentSchemaVersion tracks the current database schema version
	CurrentSchemaVersion = 1
)

// InitialSchema contains the SQL statements to create the initial database schema
var InitialSchema = []string{
	// Schema version tracking table
	`CREATE TABLE IF NOT EXISTS schema_version (
		version INTEGER PRIMARY KEY,
		applied_at INTEGER NOT NULL
	)`,

	// Entities table - nodes in the knowledge graph
	`CREATE TABLE IF NOT EXISTS entities (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		type TEXT NOT NULL,
		name TEXT NOT NULL,
		embedding BLOB,
		created_at INTEGER NOT NULL,
		last_accessed INTEGER NOT NULL,
		access_count INTEGER DEFAULT 0,
		metadata TEXT
	)`,

	// Indexes for entities
	`CREATE INDEX IF NOT EXISTS idx_entities_name ON entities(name)`,
	`CREATE INDEX IF NOT EXISTS idx_entities_type ON entities(type)`,
	`CREATE INDEX IF NOT EXISTS idx_entities_last_accessed ON entities(last_accessed)`,

	// Edges table - relationships between entities
	`CREATE TABLE IF NOT EXISTS edges (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		from_id INTEGER NOT NULL,
		to_id INTEGER NOT NULL,
		edge_type TEXT NOT NULL,
		weight REAL DEFAULT 0.5,
		last_updated INTEGER NOT NULL,
		access_count INTEGER DEFAULT 0,
		FOREIGN KEY (from_id) REFERENCES entities(id) ON DELETE CASCADE,
		FOREIGN KEY (to_id) REFERENCES entities(id) ON DELETE CASCADE
	)`,

	// Indexes for edges
	`CREATE INDEX IF NOT EXISTS idx_edges_from ON edges(from_id)`,
	`CREATE INDEX IF NOT EXISTS idx_edges_to ON edges(to_id)`,
	`CREATE INDEX IF NOT EXISTS idx_edges_weight ON edges(weight DESC)`,

	// Conversations table
	`CREATE TABLE IF NOT EXISTS conversations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL,
		timestamp INTEGER NOT NULL,
		summary TEXT,
		summary_embedding BLOB
	)`,

	// Indexes for conversations
	`CREATE INDEX IF NOT EXISTS idx_conversations_user ON conversations(user_id)`,
	`CREATE INDEX IF NOT EXISTS idx_conversations_timestamp ON conversations(timestamp DESC)`,

	// Conversation entities junction table
	`CREATE TABLE IF NOT EXISTS conversation_entities (
		conversation_id INTEGER NOT NULL,
		entity_id INTEGER NOT NULL,
		weight REAL DEFAULT 1.0,
		PRIMARY KEY (conversation_id, entity_id),
		FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE CASCADE,
		FOREIGN KEY (entity_id) REFERENCES entities(id) ON DELETE CASCADE
	)`,

	// Facts table - structured knowledge
	`CREATE TABLE IF NOT EXISTS facts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		subject_id INTEGER NOT NULL,
		predicate TEXT NOT NULL,
		object_id INTEGER,
		object_literal TEXT,
		confidence REAL DEFAULT 1.0,
		source TEXT,
		created_at INTEGER NOT NULL,
		FOREIGN KEY (subject_id) REFERENCES entities(id) ON DELETE CASCADE,
		FOREIGN KEY (object_id) REFERENCES entities(id) ON DELETE CASCADE
	)`,

	// Indexes for facts
	`CREATE INDEX IF NOT EXISTS idx_facts_subject ON facts(subject_id)`,
	`CREATE INDEX IF NOT EXISTS idx_facts_predicate ON facts(predicate)`,

	// Query patterns table - for pre-computation
	`CREATE TABLE IF NOT EXISTS query_patterns (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		intent TEXT NOT NULL,
		next_intent TEXT NOT NULL,
		count INTEGER DEFAULT 1,
		probability REAL,
		last_seen INTEGER NOT NULL
	)`,

	// Unique index for query patterns
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_patterns_transition ON query_patterns(intent, next_intent)`,
}
