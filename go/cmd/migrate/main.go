package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/edgemind/embedded-assistant/internal/database"
)

func main() {
	var (
		dbPath   = flag.String("db", "/var/lib/edgemind/knowledge.db", "Path to database file")
		action   = flag.String("action", "status", "Action to perform: status, migrate, rollback, check, backup")
		backup   = flag.String("backup", "", "Backup file path (for backup action)")
	)
	flag.Parse()

	switch *action {
	case "status":
		showStatus(*dbPath)
	case "migrate":
		applyMigrations(*dbPath)
	case "rollback":
		rollbackMigration(*dbPath)
	case "check":
		checkIntegrity(*dbPath)
	case "backup":
		if *backup == "" {
			log.Fatal("Backup path required with -backup flag")
		}
		createBackup(*dbPath, *backup)
	default:
		log.Fatalf("Unknown action: %s", *action)
	}
}

func showStatus(dbPath string) {
	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Get current version
	var version int
	err = db.Conn().QueryRow("SELECT MAX(version) FROM schema_version").Scan(&version)
	if err != nil {
		log.Fatalf("Failed to get schema version: %v", err)
	}

	fmt.Printf("Database: %s\n", dbPath)
	fmt.Printf("Current schema version: %d\n", version)
	fmt.Printf("Latest schema version: %d\n", database.CurrentSchemaVersion)

	if version < database.CurrentSchemaVersion {
		fmt.Printf("Status: Migrations pending (%d available)\n", database.CurrentSchemaVersion-version)
	} else {
		fmt.Println("Status: Up to date")
	}

	// Show applied migrations
	rows, err := db.Conn().Query("SELECT version, applied_at FROM schema_version ORDER BY version")
	if err != nil {
		log.Fatalf("Failed to query migrations: %v", err)
	}
	defer rows.Close()

	fmt.Println("\nApplied migrations:")
	for rows.Next() {
		var ver int
		var appliedAt int64
		rows.Scan(&ver, &appliedAt)
		fmt.Printf("  Version %d (applied at %d)\n", ver, appliedAt)
	}
}

func applyMigrations(dbPath string) {
	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	fmt.Printf("Applying migrations to %s...\n", dbPath)

	if err := database.ApplyMigrations(db.Conn()); err != nil {
		log.Fatalf("Failed to apply migrations: %v", err)
	}

	fmt.Println("Migrations applied successfully")
	showStatus(dbPath)
}

func rollbackMigration(dbPath string) {
	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	fmt.Printf("Rolling back last migration from %s...\n", dbPath)

	if err := database.RollbackMigration(db.Conn()); err != nil {
		log.Fatalf("Failed to rollback migration: %v", err)
	}

	fmt.Println("Migration rolled back successfully")
	showStatus(dbPath)
}

func checkIntegrity(dbPath string) {
	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	fmt.Printf("Checking integrity of %s...\n", dbPath)

	if err := db.CheckIntegrity(); err != nil {
		log.Fatalf("Integrity check failed: %v", err)
	}

	fmt.Println("Integrity check passed")

	// Show database statistics
	var entityCount, edgeCount, conversationCount int
	db.Conn().QueryRow("SELECT COUNT(*) FROM entities").Scan(&entityCount)
	db.Conn().QueryRow("SELECT COUNT(*) FROM edges").Scan(&edgeCount)
	db.Conn().QueryRow("SELECT COUNT(*) FROM conversations").Scan(&conversationCount)

	fmt.Printf("\nDatabase statistics:\n")
	fmt.Printf("  Entities: %d\n", entityCount)
	fmt.Printf("  Edges: %d\n", edgeCount)
	fmt.Printf("  Conversations: %d\n", conversationCount)
}

func createBackup(dbPath, backupPath string) {
	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	fmt.Printf("Creating backup of %s to %s...\n", dbPath, backupPath)

	if err := db.Backup(backupPath); err != nil {
		log.Fatalf("Failed to create backup: %v", err)
	}

	fmt.Println("Backup created successfully")

	// Verify backup
	info, err := os.Stat(backupPath)
	if err != nil {
		log.Fatalf("Failed to stat backup file: %v", err)
	}

	fmt.Printf("Backup size: %d bytes\n", info.Size())
}
