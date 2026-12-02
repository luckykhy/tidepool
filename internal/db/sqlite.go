package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Database wraps SQLite connection
type Database struct {
	db *sql.DB
}

// NewDatabase opens or creates the SQLite database with WAL mode
func NewDatabase(dbPath string) (*Database, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// Set connection pool
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)

	d := &Database{db: db}

	// Create tables if not exist
	if err := d.createTables(); err != nil {
		db.Close()
		return nil, fmt.Errorf("create tables: %w", err)
	}

	return d, nil
}

func (d *Database) createTables() error {
	tables := []AccountTable{TableKiro, TableCursor, TableWindsurf, TableWarp, TableQoder}
	for _, table := range tables {
		query := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT NOT NULL UNIQUE,
			status TEXT NOT NULL DEFAULT 'active',
			login_count INTEGER NOT NULL DEFAULT 0,
			last_used_at TEXT DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now','localtime')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now','localtime')),
			error_message TEXT DEFAULT '',
			extra TEXT DEFAULT '{}'
		)`, string(table))
		if _, err := d.db.Exec(query); err != nil {
			return fmt.Errorf("create table %s: %w", table, err)
		}
	}
	return nil
}

// Close closes the database connection
func (d *Database) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// GetActiveAccount returns the first active account from the specified table
func (d *Database) GetActiveAccount(table AccountTable) (*Account, error) {
	query := fmt.Sprintf("SELECT id, email, status, login_count, last_used_at, created_at, updated_at, error_message, extra FROM %s WHERE status = ? ORDER BY login_count ASC LIMIT 1", string(table))
	row := d.db.QueryRow(query, StatusActive)
	return d.scanAccount(row)
}

// GetNextActiveAccount returns next active account (excluding current email)
func (d *Database) GetNextActiveAccount(table AccountTable, excludeEmail string) (*Account, error) {
	query := fmt.Sprintf("SELECT id, email, status, login_count, last_used_at, created_at, updated_at, error_message, extra FROM %s WHERE status = ? AND email != ? ORDER BY login_count ASC LIMIT 1", string(table))
	row := d.db.QueryRow(query, StatusActive, excludeEmail)
	return d.scanAccount(row)
}

// UpdateStatus updates account status
func (d *Database) UpdateStatus(table AccountTable, email, status string) error {
	query := fmt.Sprintf("UPDATE %s SET status = ?, updated_at = ? WHERE email = ?", string(table))
	_, err := d.db.Exec(query, status, NowLocal(), email)
	return err
}

// UpdateExtra updates the extra JSON field
func (d *Database) UpdateExtra(table AccountTable, email, extra string) error {
	query := fmt.Sprintf("UPDATE %s SET extra = ?, updated_at = ? WHERE email = ?", string(table))
	_, err := d.db.Exec(query, extra, NowLocal(), email)
	return err
}

// IncrementLoginCount increments login_count and updates last_used_at
func (d *Database) IncrementLoginCount(table AccountTable, email string) error {
	query := fmt.Sprintf("UPDATE %s SET login_count = login_count + 1, last_used_at = ?, updated_at = ? WHERE email = ?", string(table))
	_, err := d.db.Exec(query, NowLocal(), NowLocal(), email)
	return err
}

// InsertAccount inserts a new account
func (d *Database) InsertAccount(table AccountTable, email, extra string) error {
	query := fmt.Sprintf("INSERT OR IGNORE INTO %s (email, extra) VALUES (?, ?)", string(table))
	_, err := d.db.Exec(query, email, extra)
	return err
}

func (d *Database) scanAccount(row *sql.Row) (*Account, error) {
	a := &Account{}
	err := row.Scan(&a.ID, &a.Email, &a.Status, &a.LoginCount, &a.LastUsedAt, &a.CreatedAt, &a.UpdatedAt, &a.ErrorMessage, &a.ExtraRaw)
	if err != nil {
		return nil, err
	}
	a.ParseExtra()
	return a, nil
}
