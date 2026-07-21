package db

import (
	"encoding/json"
	"time"
)

// AccountTable represents which IDE's account table to use
type AccountTable string

const (
	TableKiro     AccountTable = "kiro_accounts"
	TableCursor   AccountTable = "cursor_accounts"
	TableWindsurf AccountTable = "windsurf_accounts"
	TableWarp     AccountTable = "warp_accounts"
	TableQoder    AccountTable = "qoder_accounts"
)

// Account status constants
const (
	StatusActive    = "active"
	StatusExhausted = "exhausted"
	StatusBanned    = "banned"
	StatusError     = "error"
)

// Account represents a row in any of the *_accounts tables
type Account struct {
	ID           int64
	Email        string
	Status       string
	LoginCount   int
	LastUsedAt   string
	CreatedAt    string
	UpdatedAt    string
	ErrorMessage string
	Extra        AccountExtra
	ExtraRaw     string // raw JSON string from DB
}

// AccountExtra stores dynamic data in the 'extra' JSON field
type AccountExtra struct {
	Token  string `json:"token,omitempty"`
	Used   int    `json:"used,omitempty"`
	Total  int    `json:"total,omitempty"`
	APIKey string `json:"api_key,omitempty"`
}

// ParseExtra parses the raw JSON extra field
func (a *Account) ParseExtra() {
	if a.ExtraRaw != "" {
		_ = json.Unmarshal([]byte(a.ExtraRaw), &a.Extra)
	}
}

// SerializeExtra converts Extra back to JSON string
func (a *Account) SerializeExtra() string {
	data, err := json.Marshal(a.Extra)
	if err != nil {
		return "{}"
	}
	return string(data)
}

// GetQuotaPercent returns usage percentage
func (a *Account) GetQuotaPercent() float64 {
	if a.Extra.Total == 0 {
		return 0
	}
	return float64(a.Extra.Used) / float64(a.Extra.Total) * 100
}

// NowLocal returns current local time as string
func NowLocal() string {
	return time.Now().Format("2006-01-02 15:04:05")
}