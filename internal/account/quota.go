package account

import (
	"tidepool/internal/db"
	"tidepool/internal/logging"
)

// QuotaTracker monitors account usage quotas
type QuotaTracker struct {
	logger        *logging.ModuleLogger
	warnThreshold float64
}

// QuotaInfo holds quota status
type QuotaInfo struct {
	Used    int
	Total   int
	Percent float64
}

// NewQuotaTracker creates a new quota tracker with 90% warning threshold
func NewQuotaTracker() *QuotaTracker {
	return &QuotaTracker{
		logger:        logging.NewModuleLogger("quota"),
		warnThreshold: 90.0,
	}
}

// Check returns quota info for the given account
func (q *QuotaTracker) Check(account *db.Account) *QuotaInfo {
	if account == nil {
		return &QuotaInfo{}
	}
	return &QuotaInfo{
		Used:    account.Extra.Used,
		Total:   account.Extra.Total,
		Percent: account.GetQuotaPercent(),
	}
}

// IsExhausted returns true if the account quota is fully used
func (q *QuotaTracker) IsExhausted(account *db.Account) bool {
	if account == nil || account.Extra.Total == 0 {
		return false
	}
	return account.Extra.Used >= account.Extra.Total
}

// IsWarning returns true if usage is >= 90%
func (q *QuotaTracker) IsWarning(account *db.Account) bool {
	if account == nil || account.Extra.Total == 0 {
		return false
	}
	percent := account.GetQuotaPercent()
	if percent >= q.warnThreshold {
		q.logger.Warn("[Quota Warning] %s used %d/%d (%.0f%%)",
			account.Email, account.Extra.Used, account.Extra.Total, percent)
		return true
	}
	return false
}

// Update updates the quota info in the account's extra field
func (q *QuotaTracker) Update(manager *Manager, account *db.Account, used, total int) {
	if account == nil {
		return
	}
	account.Extra.Used = used
	account.Extra.Total = total
	extraJSON := account.SerializeExtra()
	_ = manager.GetDatabase().UpdateExtra(manager.GetTable(), account.Email, extraJSON)
}