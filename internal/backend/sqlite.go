package backend

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type SQLiteBackend struct {
	db *sql.DB
}

func NewSQLiteBackend(dbPath string) (*SQLiteBackend, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Create tables
	if err := createTables(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return &SQLiteBackend{db: db}, nil
}

func createTables(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS objects (
			hash TEXT PRIMARY KEY,
			type TEXT NOT NULL,
			data BLOB NOT NULL,
			size INTEGER NOT NULL,
			created INTEGER NOT NULL
		);

		CREATE TABLE IF NOT EXISTS refs (
			name TEXT PRIMARY KEY,
			hash TEXT NOT NULL,
			type TEXT NOT NULL
		);

		CREATE INDEX IF NOT EXISTS idx_type ON objects(type);
	`)
	return err
}

func (sl *SQLiteBackend) WriteObject(hash string, data []byte) error {
	_, err := sl.db.Exec(`
		INSERT OR REPLACE INTO objects (hash, type, data, size, created)
		VALUES (?, ?, ?, ?, ?)
	`, hash, "blob", data, len(data), time.Now().Unix())
	return err
}

func (sl *SQLiteBackend) ReadObject(hash string) ([]byte, error) {
	var data []byte
	err := sl.db.QueryRow("SELECT data FROM objects WHERE hash = ?", hash).Scan(&data)
	if err != nil {
		return nil, fmt.Errorf("failed to read object: %w", err)
	}
	return data, nil
}

func (sl *SQLiteBackend) ObjectExists(hash string) bool {
	var exists bool
	err := sl.db.QueryRow("SELECT EXISTS(SELECT 1 FROM objects WHERE hash = ?)", hash).Scan(&exists)
	return err == nil && exists
}

func (sl *SQLiteBackend) WriteRef(name, hash string) error {
	_, err := sl.db.Exec(`
		INSERT OR REPLACE INTO refs (name, hash, type)
		VALUES (?, ?, ?)
	`, name, hash, "branch")
	return err
}

func (sl *SQLiteBackend) ReadRef(name string) (string, error) {
	var hash string
	err := sl.db.QueryRow("SELECT hash FROM refs WHERE name = ?", name).Scan(&hash)
	if err != nil {
		return "", fmt.Errorf("failed to read ref: %w", err)
	}
	return hash, nil
}

func (sl *SQLiteBackend) DeleteRef(name string) error {
	_, err := sl.db.Exec("DELETE FROM refs WHERE name = ?", name)
	return err
}

func (sl *SQLiteBackend) ListRefs(prefix string) ([]string, error) {
	rows, err := sl.db.Query("SELECT name FROM refs WHERE name LIKE ?", prefix+"%")
	if err != nil {
		return nil, fmt.Errorf("failed to list refs: %w", err)
	}
	defer rows.Close()

	var refs []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			continue
		}
		refs = append(refs, name)
	}
	return refs, nil
}

func (sl *SQLiteBackend) Close() error {
	return sl.db.Close()
}
