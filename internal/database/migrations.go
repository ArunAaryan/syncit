package database

import (
	"log"
)

func runMigrations() error {
	migrations := []string{
		// Profiles table
		`CREATE TABLE IF NOT EXISTS profiles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			source_path TEXT NOT NULL,
			destination_path TEXT NOT NULL,
			options TEXT DEFAULT '-avh --progress',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,

		// Sync History table
		`CREATE TABLE IF NOT EXISTS sync_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			profile_id INTEGER,
			source_path TEXT NOT NULL,
			destination_path TEXT NOT NULL,
			options TEXT,
			files_transferred INTEGER DEFAULT 0,
			bytes_transferred INTEGER DEFAULT 0,
			duration_seconds INTEGER DEFAULT 0,
			status TEXT CHECK(status IN ('success', 'failed', 'cancelled')) NOT NULL,
			error_message TEXT,
			started_at DATETIME,
			completed_at DATETIME,
			FOREIGN KEY (profile_id) REFERENCES profiles(id) ON DELETE SET NULL
		)`,

		// Sync State table (for resume)
		`CREATE TABLE IF NOT EXISTS sync_state (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source_path TEXT NOT NULL,
			destination_path TEXT NOT NULL,
			options TEXT,
			last_file TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,

		// Schedules table
		`CREATE TABLE IF NOT EXISTS schedules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			profile_id INTEGER,
			cron_expression TEXT NOT NULL,
			enabled BOOLEAN DEFAULT 1,
			last_run DATETIME,
			next_run DATETIME,
			FOREIGN KEY (profile_id) REFERENCES profiles(id) ON DELETE CASCADE
		)`,

		// Settings table
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT
		)`,

		// Presets table
		`CREATE TABLE IF NOT EXISTS presets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			type TEXT CHECK(type IN ('include', 'exclude')) NOT NULL,
			pattern TEXT NOT NULL,
			is_default BOOLEAN DEFAULT 0
		)`,

		// Queue table
		`CREATE TABLE IF NOT EXISTS queue (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source_path TEXT NOT NULL,
			destination_path TEXT NOT NULL,
			options TEXT,
			position INTEGER DEFAULT 0,
			status TEXT DEFAULT 'pending' CHECK(status IN ('pending', 'running', 'completed', 'failed')),
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, migration := range migrations {
		if _, err := DB.Exec(migration); err != nil {
			log.Printf("Migration failed: %v", err)
			return err
		}
	}

	// Seed default presets
	seedDefaultPresets()

	log.Println("Database migrations completed")
	return nil
}

func seedDefaultPresets() error {
	presets := []struct {
		name    string
		pattern string
		exclude bool
	}{
		{".git", ".git/", true},
		{"node_modules", "node_modules/", true},
		{"__pycache__", "__pycache__/", true},
		{".DS_Store", ".DS_Store", true},
		{".idea", ".idea/", true},
	}

	for _, p := range presets {
		_, err := DB.Exec(
			"INSERT OR IGNORE INTO presets (name, type, pattern, is_default) VALUES (?, ?, ?, 1)",
			p.name, map[bool]string{true: "exclude", false: "include"}[p.exclude], p.pattern,
		)
		if err != nil {
			return err
		}
	}

	return nil
}