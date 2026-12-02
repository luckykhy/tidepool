package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CleanOldLogs removes log files older than maxAge days from the module's log directory.
func (l *ModuleLogger) CleanOldLogs(maxAge int) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	return cleanOldLogs(l.logDir, l.module, maxAge)
}

// CleanAllOldLogs removes log files older than 30 days for all supported modules.
func CleanAllOldLogs() error {
	dataDir, err := getLogsBaseDir()
	if err != nil {
		return err
	}

	for _, module := range SupportedModules {
		logDir := filepath.Join(dataDir, module)
		if _, err := os.Stat(logDir); os.IsNotExist(err) {
			continue
		}
		if err := cleanOldLogs(logDir, module, 30); err != nil {
			return fmt.Errorf("failed to clean logs for module %s: %w", module, err)
		}
	}
	return nil
}

// getLogsBaseDir returns the base logs directory path.
func getLogsBaseDir() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", fmt.Errorf("APPDATA environment variable is not set")
	}
	return filepath.Join(appData, "Tidepool", "logs"), nil
}

// cleanOldLogs removes log files older than maxAge days in the specified directory.
func cleanOldLogs(logDir, module string, maxAge int) error {
	entries, err := os.ReadDir(logDir)
	if err != nil {
		return fmt.Errorf("failed to read log directory: %w", err)
	}

	cutoff := time.Now().AddDate(0, 0, -maxAge)
	prefix := module + "-"
	suffix := ".log"

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
			continue
		}

		// Extract date from filename: {module}-{date}.log
		dateStr := strings.TrimPrefix(name, prefix)
		dateStr = strings.TrimSuffix(dateStr, suffix)

		fileDate, err := time.Parse("20060102", dateStr)
		if err != nil {
			// Skip files with invalid date format
			continue
		}

		if fileDate.Before(cutoff) {
			logPath := filepath.Join(logDir, name)
			if err := os.Remove(logPath); err != nil {
				// Log removal failures but continue cleaning
				fmt.Fprintf(os.Stderr, "failed to remove old log file %s: %v\n", logPath, err)
			}
		}
	}

	return nil
}
