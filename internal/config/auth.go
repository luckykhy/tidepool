package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// AuthInfo holds the authentication information for the current user.
type AuthInfo struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Email    string `json:"email"`
	UserID   int64  `json:"user_id"`
}

// LoadAuth loads authentication info from %APPDATA%\Tidepool\auth.json.
// Returns nil if the file does not exist.
func LoadAuth() (*AuthInfo, error) {
	dataDir, err := GetDataDir()
	if err != nil {
		return nil, err
	}

	authPath := filepath.Join(dataDir, "auth.json")
	data, err := os.ReadFile(authPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read auth file: %w", err)
	}

	var auth AuthInfo
	if err := json.Unmarshal(data, &auth); err != nil {
		return nil, fmt.Errorf("failed to parse auth file: %w", err)
	}

	return &auth, nil
}

// SaveAuth atomically writes authentication info to %APPDATA%\Tidepool\auth.json.
// It writes to a temporary file first, then renames to ensure atomic operation.
func SaveAuth(auth *AuthInfo) error {
	dataDir, err := GetDataDir()
	if err != nil {
		return err
	}

	authPath := filepath.Join(dataDir, "auth.json")
	tmpPath := authPath + ".tmp"

	data, err := json.MarshalIndent(auth, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal auth info: %w", err)
	}

	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write temp auth file: %w", err)
	}

	if err := os.Rename(tmpPath, authPath); err != nil {
		// Clean up temp file on rename failure
		os.Remove(tmpPath)
		return fmt.Errorf("failed to rename auth file: %w", err)
	}

	return nil
}
