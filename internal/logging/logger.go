package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"tidepool/internal/config"
)

// Log levels
const (
	LevelDebug = "DEBUG"
	LevelInfo  = "INFO"
	LevelWarn  = "WARN"
	LevelError = "ERROR"
)

// SupportedModules lists all supported logging modules.
var SupportedModules = []string{
	"proxy", "auth", "qoder", "qodercli", "qoderwork", "app", "kiro",
	"account", "quota", "rotation", "replay", "launcher", "watchdog",
}

// ModuleLogger provides per-module logging with automatic file rotation.
type ModuleLogger struct {
	module  string
	logDir  string
	mu      sync.Mutex
	file    *os.File
	curDate string
}

// NewModuleLogger creates a new logger for the specified module.
// Log files are written to %APPDATA%\Tidepool\logs\{module}\.
// If the log directory cannot be created, logs will be written to stderr.
func NewModuleLogger(module string) *ModuleLogger {
	logger := &ModuleLogger{
		module: module,
	}

	dataDir, err := config.GetDataDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to get data directory: %v\n", err)
		return logger
	}

	logDir := filepath.Join(dataDir, "logs", module)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create log directory: %v\n", err)
		return logger
	}

	logger.logDir = logDir
	return logger
}

// Info logs a message at INFO level.
func (l *ModuleLogger) Info(format string, args ...interface{}) {
	l.log(LevelInfo, format, args...)
}

// Warn logs a message at WARN level.
func (l *ModuleLogger) Warn(format string, args ...interface{}) {
	l.log(LevelWarn, format, args...)
}

// Error logs a message at ERROR level.
func (l *ModuleLogger) Error(format string, args ...interface{}) {
	l.log(LevelError, format, args...)
}

// Debug logs a message at DEBUG level.
func (l *ModuleLogger) Debug(format string, args ...interface{}) {
	l.log(LevelDebug, format, args...)
}

// Close closes the current log file.
func (l *ModuleLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		err := l.file.Close()
		l.file = nil
		return err
	}
	return nil
}

// log writes a formatted log entry to the module's log file.
func (l *ModuleLogger) log(level, format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	today := now.Format("20060102")

	// Rotate file if date has changed
	if today != l.curDate {
		if l.file != nil {
			l.file.Close()
			l.file = nil
		}
		l.curDate = today
	}

	// Open file if not already open
	if l.file == nil {
		if l.logDir == "" {
			// Fallback to stderr if no logDir
			message := fmt.Sprintf(format, args...)
			fmt.Fprintf(os.Stderr, "[%s] [%s] [%s] %s\n", now.Format("2006-01-02T15:04:05"), level, l.module, message)
			return
		}
		filename := fmt.Sprintf("%s-%s.log", l.module, today)
		logPath := filepath.Join(l.logDir, filename)
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to open log file %s: %v\n", logPath, err)
			return
		}
		l.file = f
	}

	// Format message
	message := fmt.Sprintf(format, args...)
	timestamp := now.Format("2006-01-02T15:04:05")
	logLine := fmt.Sprintf("[%s] [%s] [%s] %s\n", timestamp, level, l.module, message)

	l.file.WriteString(logLine)
}