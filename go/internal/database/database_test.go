package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpen(t *testing.T) {
	// Create a temporary directory for test database
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// Open database
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Verify database file was created
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Errorf("Database file was not created")
	}

	// Verify schema version
	version, err := getSchemaVersion(db.Conn())
	if err != nil {
		t.Fatalf("Failed to get schema version: %v", err)
	}

	if version != CurrentSchemaVersion {
		t.Errorf("Expected schema version %d, got %d", CurrentSchemaVersion, version)
	}
}

func TestSchemaCreation(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Verify all tables exist
	tables := []string{
		"schema_version",
		"entities",
		"edges",
		"conversations",
		"conversation_entities",
		"facts",
		"query_patterns",
	}

	for _, table := range tables {
		var name string
		err := db.Conn().QueryRow(
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?",
			table,
		).Scan(&name)

		if err != nil {
			t.Errorf("Table %s does not exist: %v", table, err)
		}
	}
}

func TestIndexCreation(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Verify key indexes exist
	indexes := []string{
		"idx_entities_name",
		"idx_entities_type",
		"idx_entities_last_accessed",
		"idx_edges_from",
		"idx_edges_to",
		"idx_edges_weight",
		"idx_conversations_user",
		"idx_conversations_timestamp",
		"idx_facts_subject",
		"idx_facts_predicate",
		"idx_patterns_transition",
	}

	for _, index := range indexes {
		var name string
		err := db.Conn().QueryRow(
			"SELECT name FROM sqlite_master WHERE type='index' AND name=?",
			index,
		).Scan(&name)

		if err != nil {
			t.Errorf("Index %s does not exist: %v", index, err)
		}
	}
}

func TestForeignKeys(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Verify foreign keys are enabled
	var fkEnabled int
	err = db.Conn().QueryRow("PRAGMA foreign_keys").Scan(&fkEnabled)
	if err != nil {
		t.Fatalf("Failed to check foreign keys: %v", err)
	}

	if fkEnabled != 1 {
		t.Errorf("Foreign keys are not enabled")
	}
}

func TestWALMode(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Verify WAL mode is enabled
	var journalMode string
	err = db.Conn().QueryRow("PRAGMA journal_mode").Scan(&journalMode)
	if err != nil {
		t.Fatalf("Failed to check journal mode: %v", err)
	}

	if journalMode != "wal" {
		t.Errorf("Expected WAL mode, got %s", journalMode)
	}
}

func TestCheckIntegrity(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Check integrity
	if err := db.CheckIntegrity(); err != nil {
		t.Errorf("Integrity check failed: %v", err)
	}
}

func TestBackup(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	backupPath := filepath.Join(tmpDir, "backup.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Insert some test data
	_, err = db.Conn().Exec(`
		INSERT INTO entities (type, name, created_at, last_accessed)
		VALUES ('test', 'test_entity', 1234567890, 1234567890)
	`)
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	// Create backup
	if err := db.Backup(backupPath); err != nil {
		t.Fatalf("Failed to create backup: %v", err)
	}

	// Verify backup file exists
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		t.Errorf("Backup file was not created")
	}

	// Open backup and verify data
	backupDB, err := Open(backupPath)
	if err != nil {
		t.Fatalf("Failed to open backup: %v", err)
	}
	defer backupDB.Close()

	var count int
	err = backupDB.Conn().QueryRow("SELECT COUNT(*) FROM entities").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query backup: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 entity in backup, got %d", count)
	}
}

func TestMigrationIdempotency(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// Open database (applies migrations)
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	// Apply migrations again (should be idempotent)
	err = ApplyMigrations(db.Conn())
	if err != nil {
		t.Errorf("Migrations are not idempotent: %v", err)
	}

	// Verify schema version is still correct
	version, err := getSchemaVersion(db.Conn())
	if err != nil {
		t.Fatalf("Failed to get schema version: %v", err)
	}

	if version != CurrentSchemaVersion {
		t.Errorf("Expected schema version %d after reapplying migrations, got %d", CurrentSchemaVersion, version)
	}

	db.Close()
}

func TestCascadeDelete(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Insert test entities
	result, err := db.Conn().Exec(`
		INSERT INTO entities (type, name, created_at, last_accessed)
		VALUES ('test', 'entity1', 1234567890, 1234567890)
	`)
	if err != nil {
		t.Fatalf("Failed to insert entity1: %v", err)
	}
	entity1ID, _ := result.LastInsertId()

	result, err = db.Conn().Exec(`
		INSERT INTO entities (type, name, created_at, last_accessed)
		VALUES ('test', 'entity2', 1234567890, 1234567890)
	`)
	if err != nil {
		t.Fatalf("Failed to insert entity2: %v", err)
	}
	entity2ID, _ := result.LastInsertId()

	// Insert edge between entities
	_, err = db.Conn().Exec(`
		INSERT INTO edges (from_id, to_id, edge_type, last_updated)
		VALUES (?, ?, 'test_edge', 1234567890)
	`, entity1ID, entity2ID)
	if err != nil {
		t.Fatalf("Failed to insert edge: %v", err)
	}

	// Delete entity1
	_, err = db.Conn().Exec("DELETE FROM entities WHERE id = ?", entity1ID)
	if err != nil {
		t.Fatalf("Failed to delete entity: %v", err)
	}

	// Verify edge was cascade deleted
	var edgeCount int
	err = db.Conn().QueryRow("SELECT COUNT(*) FROM edges WHERE from_id = ?", entity1ID).Scan(&edgeCount)
	if err != nil {
		t.Fatalf("Failed to count edges: %v", err)
	}

	if edgeCount != 0 {
		t.Errorf("Expected 0 edges after cascade delete, got %d", edgeCount)
	}
}
