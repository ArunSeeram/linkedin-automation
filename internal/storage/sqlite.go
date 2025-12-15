package storage

import (
	"database/sql"
	"errors"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Storage provides simple state persistence for the automation PoC.
type Storage struct {
	db *sql.DB
}

// New initializes SQLite storage.
func New(dbPath string) (*Storage, error) {
	if dbPath == "" {
		return nil, errors.New("storage path cannot be empty")
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	s := &Storage{db: db}

	if err := s.initSchema(); err != nil {
		return nil, err
	}

	return s, nil
}

// initSchema creates required tables if they do not exist.
func (s *Storage) initSchema() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS actions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			profile_url TEXT UNIQUE,
			action_type TEXT,
			created_at DATETIME
		);`,
	}

	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}

	return nil
}

// HasAction checks whether an action was already performed for a profile.
func (s *Storage) HasAction(profileURL string) bool {
	row := s.db.QueryRow(
		`SELECT COUNT(1) FROM actions WHERE profile_url = ?`,
		profileURL,
	)

	var count int
	_ = row.Scan(&count)

	return count > 0
}

// SaveAction records a performed action.
func (s *Storage) SaveAction(profileURL, actionType string) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO actions (profile_url, action_type, created_at)
		 VALUES (?, ?, ?)`,
		profileURL,
		actionType,
		time.Now(),
	)

	return err
}

// Close closes the database connection.
func (s *Storage) Close() error {
	return s.db.Close()
}

