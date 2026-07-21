package account

import (
	"sync"

	"tidepool/internal/db"
	"tidepool/internal/logging"
)

// Manager handles account pool operations
type Manager struct {
	database *db.Database
	table    db.AccountTable
	current  *db.Account
	mu       sync.RWMutex
	logger   *logging.ModuleLogger
}

// NewManager creates a new account manager
func NewManager(database *db.Database, table db.AccountTable) *Manager {
	return &Manager{
		database: database,
		table:    table,
		logger:   logging.NewModuleLogger("account"),
	}
}

// LoadInitialAccount loads the first active account from the database
func (m *Manager) LoadInitialAccount() error {
	account, err := m.database.GetActiveAccount(m.table)
	if err != nil {
		m.logger.Warn("No active account found: %v", err)
		return err
	}
	m.mu.Lock()
	m.current = account
	m.mu.Unlock()
	m.logger.Info("Loaded initial account: %s", account.Email)
	return nil
}

// GetCurrentAccount returns the current active account
func (m *Manager) GetCurrentAccount() *db.Account {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.current
}

// GetCurrentToken returns the token for the current account (for proxy injection)
func (m *Manager) GetCurrentToken() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.current == nil {
		return ""
	}
	if m.current.Extra.Token != "" {
		return m.current.Extra.Token
	}
	return m.current.Extra.APIKey
}

// SetCurrentAccount sets the current active account
func (m *Manager) SetCurrentAccount(account *db.Account) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.current = account
}

// SwitchToNext switches to the next available active account
func (m *Manager) SwitchToNext() (*db.Account, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	excludeEmail := ""
	if m.current != nil {
		excludeEmail = m.current.Email
	}

	next, err := m.database.GetNextActiveAccount(m.table, excludeEmail)
	if err != nil {
		return nil, err
	}

	// Mark current as exhausted
	if m.current != nil {
		_ = m.database.UpdateStatus(m.table, m.current.Email, db.StatusExhausted)
	}

	// Activate new account
	_ = m.database.IncrementLoginCount(m.table, next.Email)
	m.current = next
	return next, nil
}

// GetDatabase returns the underlying database
func (m *Manager) GetDatabase() *db.Database {
	return m.database
}

// GetTable returns the account table
func (m *Manager) GetTable() db.AccountTable {
	return m.table
}