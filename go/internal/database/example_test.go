package database_test

import (
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/edgemind/embedded-assistant/internal/database"
)

// Example demonstrates basic database operations
func Example() {
	// Open database
	db, err := database.Open("/tmp/example.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Insert an entity
	result, err := db.Conn().Exec(`
		INSERT INTO entities (type, name, created_at, last_accessed)
		VALUES (?, ?, ?, ?)
	`, "person", "Alice", time.Now().Unix(), time.Now().Unix())
	if err != nil {
		log.Fatal(err)
	}

	entityID, _ := result.LastInsertId()
	fmt.Printf("Created entity with ID: %d\n", entityID)

	// Query the entity
	var name string
	err = db.Conn().QueryRow("SELECT name FROM entities WHERE id = ?", entityID).Scan(&name)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Entity name: %s\n", name)
}

// ExampleEmbedding demonstrates storing and retrieving embeddings
func Example_embedding() {
	db, err := database.Open("/tmp/example_embedding.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Create a sample 768-dimensional embedding
	embedding := make([]float32, 768)
	for i := range embedding {
		embedding[i] = float32(i) * 0.001
	}

	// Convert to bytes for storage
	embeddingBytes := make([]byte, len(embedding)*4)
	for i, v := range embedding {
		binary.LittleEndian.PutUint32(embeddingBytes[i*4:], math.Float32bits(v))
	}

	// Insert entity with embedding
	result, err := db.Conn().Exec(`
		INSERT INTO entities (type, name, embedding, created_at, last_accessed)
		VALUES (?, ?, ?, ?, ?)
	`, "concept", "machine_learning", embeddingBytes, time.Now().Unix(), time.Now().Unix())
	if err != nil {
		log.Fatal(err)
	}

	entityID, _ := result.LastInsertId()

	// Retrieve and decode embedding
	var storedBytes []byte
	err = db.Conn().QueryRow("SELECT embedding FROM entities WHERE id = ?", entityID).Scan(&storedBytes)
	if err != nil {
		log.Fatal(err)
	}

	// Convert bytes back to float32 array
	retrievedEmbedding := make([]float32, len(storedBytes)/4)
	for i := range retrievedEmbedding {
		bits := binary.LittleEndian.Uint32(storedBytes[i*4:])
		retrievedEmbedding[i] = math.Float32frombits(bits)
	}

	fmt.Printf("Embedding dimension: %d\n", len(retrievedEmbedding))
	fmt.Printf("First value: %.3f\n", retrievedEmbedding[0])
}

// ExampleEdges demonstrates creating relationships between entities
func Example_edges() {
	db, err := database.Open("/tmp/example_edges.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	now := time.Now().Unix()

	// Create two entities
	result1, _ := db.Conn().Exec(`
		INSERT INTO entities (type, name, created_at, last_accessed)
		VALUES (?, ?, ?, ?)
	`, "person", "Bob", now, now)
	bobID, _ := result1.LastInsertId()

	result2, _ := db.Conn().Exec(`
		INSERT INTO entities (type, name, created_at, last_accessed)
		VALUES (?, ?, ?, ?)
	`, "device", "smart_light", now, now)
	lightID, _ := result2.LastInsertId()

	// Create edge between them
	_, err = db.Conn().Exec(`
		INSERT INTO edges (from_id, to_id, edge_type, weight, last_updated)
		VALUES (?, ?, ?, ?, ?)
	`, bobID, lightID, "controls", 0.8, now)
	if err != nil {
		log.Fatal(err)
	}

	// Query edges
	rows, err := db.Conn().Query(`
		SELECT e1.name, edge_type, e2.name, weight
		FROM edges
		JOIN entities e1 ON edges.from_id = e1.id
		JOIN entities e2 ON edges.to_id = e2.id
		WHERE e1.id = ?
	`, bobID)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var from, edgeType, to string
		var weight float64
		rows.Scan(&from, &edgeType, &to, &weight)
		fmt.Printf("%s -[%s:%.1f]-> %s\n", from, edgeType, weight, to)
	}
}

// ExampleQueryPatterns demonstrates storing query patterns for pre-computation
func Example_queryPatterns() {
	db, err := database.Open("/tmp/example_patterns.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	now := time.Now().Unix()

	// Insert query patterns
	patterns := []struct {
		intent     string
		nextIntent string
		count      int
		prob       float64
	}{
		{"weather_query", "temperature_query", 45, 0.75},
		{"weather_query", "forecast_query", 15, 0.25},
		{"lights_on", "lights_off", 50, 0.83},
	}

	for _, p := range patterns {
		_, err := db.Conn().Exec(`
			INSERT INTO query_patterns (intent, next_intent, count, probability, last_seen)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(intent, next_intent) DO UPDATE SET
				count = count + 1,
				probability = excluded.probability,
				last_seen = excluded.last_seen
		`, p.intent, p.nextIntent, p.count, p.prob, now)
		if err != nil {
			log.Fatal(err)
		}
	}

	// Query high-probability patterns
	rows, err := db.Conn().Query(`
		SELECT intent, next_intent, probability
		FROM query_patterns
		WHERE probability > 0.7
		ORDER BY probability DESC
	`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("High-probability query patterns:")
	for rows.Next() {
		var intent, nextIntent string
		var prob float64
		rows.Scan(&intent, &nextIntent, &prob)
		fmt.Printf("  %s -> %s (%.0f%%)\n", intent, nextIntent, prob*100)
	}
}

// ExampleBackup demonstrates creating database backups
func Example_backup() {
	db, err := database.Open("/tmp/example_backup.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Insert some data
	db.Conn().Exec(`
		INSERT INTO entities (type, name, created_at, last_accessed)
		VALUES ('test', 'backup_test', 1234567890, 1234567890)
	`)

	// Create backup
	backupPath := "/tmp/example_backup_copy.db"
	if err := db.Backup(backupPath); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Backup created successfully")

	// Verify backup
	backupDB, err := database.Open(backupPath)
	if err != nil {
		log.Fatal(err)
	}
	defer backupDB.Close()

	var count int
	backupDB.Conn().QueryRow("SELECT COUNT(*) FROM entities").Scan(&count)
	fmt.Printf("Backup contains %d entities\n", count)
}
