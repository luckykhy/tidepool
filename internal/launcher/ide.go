package launcher

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"tidepool/internal/config"
	"tidepool/internal/logging"
)

// IDEType represents supported IDE types
type IDEType string

const (
	IDEKiro     IDEType = "kiro"
	IDEQoder    IDEType = "qoder"
	IDEQoderCLI IDEType = "qodercli"
	IDEWindsurf IDEType = "windsurf"
	IDECursor   IDEType = "cursor"
)

// IDELauncher manages IDE process launching
type IDELauncher struct {
	config    *config.Settings
	logger    *logging.ModuleLogger
	processes map[IDEType]*os.Process
}

// NewIDELauncher creates a new IDE launcher
func NewIDELauncher(cfg *config.Settings) *IDELauncher {
	return &IDELauncher{
		config:    cfg,
		logger:    logging.NewModuleLogger("launcher"),
		processes: make(map[IDEType]*os.Process),
	}
}

// LaunchWithProxy starts an IDE with proxy configuration
func (l *IDELauncher) LaunchWithProxy(ideType IDEType, proxyPort int) (*os.Process, error) {
	exePath, err := l.getExecutablePath(ideType)
	if err != nil {
		return nil, err
	}

	args := []string{}
	// QoderCLI doesn't need proxy args
	if ideType != IDEQoderCLI {
		args = append(args,
			fmt.Sprintf("--proxy-server=http://127.0.0.1:%d", proxyPort),
			"--proxy-bypass-list=<local>;localhost;127.0.0.1",
			"--disable-quic",
			"--disable-features=NetworkServiceInProcess,UseDnsHttpsSvcb",
		)
	}

	cmd := exec.Command(exePath, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", ideType, err)
	}

	l.processes[ideType] = cmd.Process
	l.logger.Info("Launched %s (PID: %d)", ideType, cmd.Process.Pid)
	return cmd.Process, nil
}

// StopAll terminates all launched IDE processes
func (l *IDELauncher) StopAll() {
	for ide, proc := range l.processes {
		if proc != nil {
			l.logger.Info("Stopping %s (PID: %d)", ide, proc.Pid)
			proc.Kill()
		}
	}
}

func (l *IDELauncher) getExecutablePath(ideType IDEType) (string, error) {
	basePath, ok := l.config.IDEPaths[string(ideType)]
	if !ok || basePath == "" {
		return "", fmt.Errorf("IDE path not configured for %s", ideType)
	}

	var exeName string
	switch ideType {
	case IDEKiro:
		exeName = "Kiro.exe"
	case IDEQoder:
		exeName = "Qoder.exe"
	case IDEQoderCLI:
		exeName = "qodercli.exe"
	case IDEWindsurf:
		exeName = "Windsurf.exe"
	case IDECursor:
		exeName = "Cursor.exe"
	default:
		return "", fmt.Errorf("unknown IDE type: %s", ideType)
	}

	fullPath := filepath.Join(basePath, exeName)
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return "", fmt.Errorf("executable not found: %s", fullPath)
	}
	return fullPath, nil
}
