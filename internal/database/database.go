package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Initialize(dbPath string) error {
	// Ensure the directory exists
	dir := dbPath[:len(dbPath)-len("/syncit.db")]
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Printf("Warning: Could not create database directory: %v", err)
	}

	// Create or open the database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	DB = db

	// Run migrations
	if err := runMigrations(); err != nil {
		return err
	}

	log.Println("Database initialized successfully")
	return nil
}

func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}