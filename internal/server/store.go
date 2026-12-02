package server

import (
	"database/sql"
	"fmt"
	"sync"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
	mu sync.Mutex
}

func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("set WAL: %w", err)
	}

	s := &Store{db: db}
	if err := s.createTables(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'user',
			daily_quota INTEGER NOT NULL DEFAULT 50,
			created_at TEXT NOT NULL DEFAULT (datetime('now','localtime')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now','localtime'))
		)`,
		`CREATE TABLE IF NOT EXISTS account_pool (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ide_type TEXT NOT NULL,
			email TEXT NOT NULL,
			account_token TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			used_quota INTEGER NOT NULL DEFAULT 0,
			total_quota INTEGER NOT NULL DEFAULT 100,
			allocated_to INTEGER NOT NULL DEFAULT 0,
			allocate_count INTEGER NOT NULL DEFAULT 0,
			last_alloc_at TEXT DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now','localtime')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now','localtime')),
			UNIQUE(ide_type, email)
		)`,
		`CREATE TABLE IF NOT EXISTS audit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			action TEXT NOT NULL,
			user_id INTEGER NOT NULL DEFAULT 0,
			email TEXT DEFAULT '',
			ip_addr TEXT DEFAULT '',
			detail TEXT DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now','localtime'))
		)`,
	}
	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("create table: %w", err)
		}
	}
	return nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) CreateUser(username, passwordHash, role string, dailyQuota int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(
		`INSERT INTO users (username, password_hash, role, daily_quota) VALUES (?, ?, ?, ?)`,
		username, passwordHash, role, dailyQuota,
	)
	return err
}

func (s *Store) GetUserByUsername(username string) (*User, error) {
	row := s.db.QueryRow(
		`SELECT id, username, password_hash, role, daily_quota, created_at, updated_at FROM users WHERE username = ?`,
		username,
	)
	u := &User{}
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.DailyQuota, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

func (s *Store) ListUsers() ([]User, error) {
	rows, err := s.db.Query(`SELECT id, username, password_hash, role, daily_quota, created_at, updated_at FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.DailyQuota, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (s *Store) AllocateAccount(ideType string, userID int64) (*PoolAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	row := tx.QueryRow(
		`SELECT id, ide_type, email, account_token, status, used_quota, total_quota, allocated_to, allocate_count, last_alloc_at, created_at, updated_at
		 FROM account_pool WHERE ide_type = ? AND status = 'active'
		 ORDER BY allocate_count ASC, last_alloc_at ASC LIMIT 1`, ideType)
	a := &PoolAccount{}
	err = row.Scan(&a.ID, &a.IDEType, &a.Email, &a.AccountToken, &a.Status, &a.UsedQuota, &a.TotalQuota, &a.AllocatedTo, &a.AllocateCount, &a.LastAllocAt, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no available account for type: %s", ideType)
		}
		return nil, err
	}
	_, err = tx.Exec(`UPDATE account_pool SET allocated_to = ?, allocate_count = allocate_count + 1, last_alloc_at = datetime('now','localtime'), updated_at = datetime('now','localtime') WHERE id = ?`, userID, a.ID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	a.AllocatedTo = userID
	a.AllocateCount++
	return a, nil
}

func (s *Store) GetAccountByEmail(ideType, email string) (*PoolAccount, error) {
	row := s.db.QueryRow(
		`SELECT id, ide_type, email, account_token, status, used_quota, total_quota, allocated_to, allocate_count, last_alloc_at, created_at, updated_at
		 FROM account_pool WHERE ide_type = ? AND email = ?`, ideType, email)
	a := &PoolAccount{}
	err := row.Scan(&a.ID, &a.IDEType, &a.Email, &a.AccountToken, &a.Status, &a.UsedQuota, &a.TotalQuota, &a.AllocatedTo, &a.AllocateCount, &a.LastAllocAt, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return a, nil
}

func (s *Store) UpdateAccountStatus(ideType, email, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE account_pool SET status = ?, updated_at = datetime('now','localtime') WHERE ide_type = ? AND email = ?`, status, ideType, email)
	return err
}

func (s *Store) UpdateAccountQuota(ideType, email string, used, total int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE account_pool SET used_quota = ?, total_quota = ?, updated_at = datetime('now','localtime') WHERE ide_type = ? AND email = ?`, used, total, ideType, email)
	return err
}

func (s *Store) AddAccount(ideType, email, token string, totalQuota int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`INSERT INTO account_pool (ide_type, email, account_token, total_quota) VALUES (?, ?, ?, ?)`, ideType, email, token, totalQuota)
	return err
}

func (s *Store) DeleteAccount(ideType, email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`DELETE FROM account_pool WHERE ide_type = ? AND email = ?`, ideType, email)
	return err
}

func (s *Store) ListAccounts(ideType string) ([]PoolAccount, error) {
	rows, err := s.db.Query(
		`SELECT id, ide_type, email, account_token, status, used_quota, total_quota, allocated_to, allocate_count, last_alloc_at, created_at, updated_at
		 FROM account_pool WHERE ide_type = ? ORDER BY id`, ideType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var accounts []PoolAccount
	for rows.Next() {
		var a PoolAccount
		if err := rows.Scan(&a.ID, &a.IDEType, &a.Email, &a.AccountToken, &a.Status, &a.UsedQuota, &a.TotalQuota, &a.AllocatedTo, &a.AllocateCount, &a.LastAllocAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (s *Store) GetPoolStats(ideType string) (total, active, exhausted, banned int, err error) {
	row := s.db.QueryRow(`SELECT COUNT(*) FROM account_pool WHERE ide_type = ?`, ideType)
	if err = row.Scan(&total); err != nil { return }
	row = s.db.QueryRow(`SELECT COUNT(*) FROM account_pool WHERE ide_type = ? AND status = 'active'`, ideType)
	if err = row.Scan(&active); err != nil { return }
	row = s.db.QueryRow(`SELECT COUNT(*) FROM account_pool WHERE ide_type = ? AND status = 'exhausted'`, ideType)
	if err = row.Scan(&exhausted); err != nil { return }
	row = s.db.QueryRow(`SELECT COUNT(*) FROM account_pool WHERE ide_type = ? AND status = 'banned'`, ideType)
	if err = row.Scan(&banned); err != nil { return }
	return
}

func (s *Store) GetUserDailyAllocCount(userID int64, date string) (int, error) {
	row := s.db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE user_id = ? AND action = 'fetch' AND created_at LIKE ?`, userID, date+"%")
	var count int
	err := row.Scan(&count)
	return count, err
}

func (s *Store) InsertAuditLog(action string, userID int64, email, ip, detail string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`INSERT INTO audit_log (action, user_id, email, ip_addr, detail) VALUES (?, ?, ?, ?, ?)`, action, userID, email, ip, detail)
	return err
}

func (s *Store) ListAuditLogs(limit int) ([]AuditLog, error) {
	rows, err := s.db.Query(`SELECT id, action, user_id, email, ip_addr, detail, created_at FROM audit_log ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []AuditLog
	for rows.Next() {
		var l AuditLog
		if err := rows.Scan(&l.ID, &l.Action, &l.UserID, &l.Email, &l.IPAddr, &l.Detail, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}
