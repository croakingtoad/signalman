// Package database provides SQLite database operations for Nametag TUI
package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/mattogodoy/nametag-tui/internal/models"
)

// DB wraps the SQLite database connection
type DB struct {
	*sql.DB
}

// New creates a new database connection
func New(dbPath string) (*DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	d := &DB{db}

	// Run migrations
	if err := d.migrate(); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return d, nil
}

// migrate runs database migrations
func (db *DB) migrate() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			name TEXT NOT NULL,
			surname TEXT,
			nickname TEXT,
			theme TEXT DEFAULT 'DARK',
			date_format TEXT DEFAULT 'MDY',
			language TEXT DEFAULT 'en',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS relationship_types (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			name TEXT NOT NULL,
			label TEXT NOT NULL,
			color TEXT,
			inverse_id TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (inverse_id) REFERENCES relationship_types(id) ON DELETE SET NULL
		)`,

		`CREATE TABLE IF NOT EXISTS people (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			name TEXT NOT NULL,
			surname TEXT,
			middle_name TEXT,
			second_last_name TEXT,
			nickname TEXT,
			last_contact DATETIME,
			notes TEXT,
			relationship_to_user_id TEXT,
			contact_reminder_enabled INTEGER DEFAULT 0,
			contact_reminder_interval INTEGER,
			contact_reminder_interval_unit TEXT,
			last_contact_reminder_sent DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (relationship_to_user_id) REFERENCES relationship_types(id) ON DELETE SET NULL
		)`,

		`CREATE TABLE IF NOT EXISTS groups (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			name TEXT NOT NULL,
			description TEXT,
			color TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,

		`CREATE TABLE IF NOT EXISTS person_groups (
			person_id TEXT NOT NULL,
			group_id TEXT NOT NULL,
			added_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (person_id, group_id),
			FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
			FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
		)`,

		`CREATE TABLE IF NOT EXISTS relationships (
			id TEXT PRIMARY KEY,
			person_id TEXT NOT NULL,
			related_person_id TEXT NOT NULL,
			relationship_type_id TEXT,
			notes TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME,
			FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE,
			FOREIGN KEY (related_person_id) REFERENCES people(id) ON DELETE CASCADE,
			FOREIGN KEY (relationship_type_id) REFERENCES relationship_types(id) ON DELETE SET NULL
		)`,

		`CREATE TABLE IF NOT EXISTS important_dates (
			id TEXT PRIMARY KEY,
			person_id TEXT NOT NULL,
			title TEXT NOT NULL,
			date DATETIME NOT NULL,
			reminder_enabled INTEGER DEFAULT 0,
			reminder_type TEXT,
			reminder_interval INTEGER,
			reminder_interval_unit TEXT,
			last_reminder_sent DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME,
			FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE
		)`,

		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,

		// Create indexes for performance
		`CREATE INDEX IF NOT EXISTS idx_people_user_id ON people(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_people_name ON people(user_id, name)`,
		`CREATE INDEX IF NOT EXISTS idx_groups_user_id ON groups(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_relationships_person_id ON relationships(person_id)`,
		`CREATE INDEX IF NOT EXISTS idx_relationships_related_person_id ON relationships(related_person_id)`,
		`CREATE INDEX IF NOT EXISTS idx_important_dates_person_id ON important_dates(person_id)`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	return nil
}

// generateID generates a unique ID (simple implementation)
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// EnsureDefaultUser ensures a default user exists and returns it
func (db *DB) EnsureDefaultUser() (*models.User, error) {
	var user models.User
	row := db.QueryRow("SELECT id, email, name, surname, nickname, theme, date_format, language, created_at, updated_at FROM users LIMIT 1")
	err := row.Scan(&user.ID, &user.Email, &user.Name, &user.Surname, &user.Nickname, &user.Theme, &user.DateFormat, &user.Language, &user.CreatedAt, &user.UpdatedAt)
	if err == sql.ErrNoRows {
		// Create default user
		user = models.User{
			ID:         generateID(),
			Email:      "local@nametag.local",
			Name:       "Local User",
			Theme:      models.ThemeDark,
			DateFormat: models.DateFormatMDY,
			Language:   "en",
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		_, err = db.Exec(
			"INSERT INTO users (id, email, name, surname, nickname, theme, date_format, language, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			user.ID, user.Email, user.Name, user.Surname, user.Nickname, user.Theme, user.DateFormat, user.Language, user.CreatedAt, user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create default user: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("failed to query user: %w", err)
	}
	return &user, nil
}

// UpdateUserSettings updates the user's settings
func (db *DB) UpdateUserSettings(userID string, theme models.Theme, dateFormat models.DateFormat, language string) error {
	_, err := db.Exec(
		"UPDATE users SET theme = ?, date_format = ?, language = ?, updated_at = ? WHERE id = ?",
		theme, dateFormat, language, time.Now(), userID,
	)
	return err
}
