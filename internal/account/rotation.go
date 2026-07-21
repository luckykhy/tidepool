package account

import (
	"fmt"
	"sync"
	"time"

	"tidepool/internal/db"
	"tidepool/internal/logging"
)

// CloudAuthProvider interface for cloud account fetching
type CloudAuthProvider interface {
	FetchNewAccount(ideType string) (*CloudAccount, error)
}

// CloudAccount represents an account from the cloud pool
type CloudAccount struct {
	Email string
	Token string
	Used  int
	Total int
}

// RotationEngine handles automatic account switching
type RotationEngine struct {
	manager    *Manager
	cloudAuth  CloudAuthProvider
	logger     *logging.ModuleLogger
	dailyCount int
	dailyLimit int
	lastReset  time.Time
	mu         sync.Mutex
}

// NewRotationEngine creates a rotation engine with specified daily limit
func NewRotationEngine(manager *Manager, dailyLimit int) *RotationEngine {
	return &RotationEngine{
		manager:    manager,
		logger:     logging.NewModuleLogger("rotation"),
		dailyLimit: dailyLimit,
		lastReset:  time.Now(),
	}
}

// SetCloudAuth injects the cloud authentication provider
func (r *RotationEngine) SetCloudAuth(ca CloudAuthProvider) {
	r.cloudAuth = ca
}

// CanRotate checks if rotation is allowed (under daily limit)
func (r *RotationEngine) CanRotate() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.checkDailyReset()
	return r.dailyCount < r.dailyLimit
}

// GetDailyCount returns current rotation count and limit
func (r *RotationEngine) GetDailyCount() (int, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.checkDailyReset()
	return r.dailyCount, r.dailyLimit
}

// TriggerRotation performs account rotation
func (r *RotationEngine) TriggerRotation(reason string) (*db.Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.checkDailyReset()

	if r.dailyCount >= r.dailyLimit {
		return nil, fmt.Errorf("daily rotation limit reached (%d/%d)", r.dailyCount, r.dailyLimit)
	}

	oldAccount := r.manager.GetCurrentAccount()
	oldEmail := ""
	if oldAccount != nil {
		oldEmail = oldAccount.Email
		_ = r.manager.GetDatabase().UpdateStatus(r.manager.GetTable(), oldEmail, db.StatusExhausted)
	}

	// Try cloud pool first
	var newAccount *db.Account
	if r.cloudAuth != nil {
		cloudAcc, err := r.cloudAuth.FetchNewAccount(string(r.manager.GetTable()))
		if err == nil && cloudAcc != nil {
			extra := fmt.Sprintf(`{"token":"%s","used":%d,"total":%d}`, cloudAcc.Token, cloudAcc.Used, cloudAcc.Total)
			_ = r.manager.GetDatabase().InsertAccount(r.manager.GetTable(), cloudAcc.Email, extra)
			newAccount = &db.Account{
				Email:  cloudAcc.Email,
				Status: db.StatusActive,
				Extra: db.AccountExtra{
					Token: cloudAcc.Token,
					Used:  cloudAcc.Used,
					Total: cloudAcc.Total,
				},
			}
			r.logger.Info("Fetched new account from cloud pool: %s", cloudAcc.Email)
		}
	}

	// Fallback to local DB
	if newAccount == nil {
		var err error
		newAccount, err = r.manager.database.GetNextActiveAccount(r.manager.table, oldEmail)
		if err != nil {
			return nil, fmt.Errorf("no available account: %w", err)
		}
	}

	// Switch
	r.manager.SetCurrentAccount(newAccount)
	_ = r.manager.GetDatabase().IncrementLoginCount(r.manager.GetTable(), newAccount.Email)
	r.dailyCount++

	r.logger.Info("Rotation: %s -> %s (%d/%d today)", oldEmail, newAccount.Email, r.dailyCount, r.dailyLimit)

	return newAccount, nil
}

// checkDailyReset resets counter at midnight
func (r *RotationEngine) checkDailyReset() {
	now := time.Now()
	if now.Day() != r.lastReset.Day() || now.Month() != r.lastReset.Month() {
		r.dailyCount = 0
		r.lastReset = now
	}
}