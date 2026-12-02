package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Settings holds the application configuration loaded from settings.json.
type Settings struct {
	ProxyPort            int                    `json:"proxyPort"`
	IDEPaths             map[string]string      `json:"idePaths"`
	PoolSources          map[string]interface{} `json:"poolSources"`
	WarpTemplateMode     string                 `json:"warpTemplateMode"`
	ClashEnabled         bool                   `json:"clashEnabled"`
	ClashAPIUrl          string                 `json:"clashApiUrl"`
	ClashSecret          string                 `json:"clashSecret"`
	ClashProxyGroup      string                 `json:"clashProxyGroup"`
	ClashExcludePatterns string                 `json:"clashExcludePatterns"`
	QoderSwitchEnabled   bool                   `json:"qoderSwitchEnabled"`
	QoderTarget          string                 `json:"qoderTarget"`
}

// GetDataDir returns the application data directory path (%APPDATA%\Tidepool\).
// It ensures the directory exists by creating it if necessary.
func GetDataDir() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", fmt.Errorf("APPDATA environment variable is not set")
	}
	dataDir := filepath.Join(appData, "Tidepool")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create data directory: %w", err)
	}
	return dataDir, nil
}

// DefaultSettings returns a new Settings struct with default values.
func DefaultSettings() *Settings {
	return &Settings{
		ProxyPort:            18080,
		IDEPaths:             make(map[string]string),
		PoolSources:          make(map[string]interface{}),
		WarpTemplateMode:     "generated",
		ClashEnabled:         false,
		ClashAPIUrl:          "127.0.0.1:9097",
		ClashSecret:          "",
		ClashProxyGroup:      "",
		ClashExcludePatterns: "",
		QoderSwitchEnabled:   true,
		QoderTarget:          "qoder",
	}
}

// LoadSettings loads the application settings from %APPDATA%\Tidepool\settings.json.
// If the file does not exist, it creates a default settings file and returns default values.
func LoadSettings() (*Settings, error) {
	dataDir, err := GetDataDir()
	if err != nil {
		return nil, err
	}

	settingsPath := filepath.Join(dataDir, "settings.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Create default settings file
			defaults := DefaultSettings()
			if writeErr := writeSettingsFile(settingsPath, defaults); writeErr != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not write default settings: %v\n", writeErr)
			}
			return defaults, nil
		}
		return nil, fmt.Errorf("failed to read settings file: %w", err)
	}

	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("failed to parse settings file: %w", err)
	}

	// Ensure maps are initialized
	if settings.IDEPaths == nil {
		settings.IDEPaths = make(map[string]string)
	}
	if settings.PoolSources == nil {
		settings.PoolSources = make(map[string]interface{})
	}

	return &settings, nil
}

// writeSettingsFile writes settings to the given path as formatted JSON.
func writeSettingsFile(path string, s *Settings) error {
	data, err := json.MarshalIndent(s, "", "    ")
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}
