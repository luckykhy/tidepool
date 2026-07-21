package launcher

import (
	"sync"
	"time"

	"tidepool/internal/logging"
)

// Watchdog monitors IDE processes
type Watchdog struct {
	logger    *logging.ModuleLogger
	processes map[IDEType]*WatchedProcess
	mu        sync.Mutex
	stopCh    chan struct{}
	wg        sync.WaitGroup
}

// WatchedProcess represents a monitored process
type WatchedProcess struct {
	IDE       IDEType
	PID       int
	StartedAt time.Time
	alive     bool
}

// NewWatchdog creates a new watchdog
func NewWatchdog() *Watchdog {
	w := &Watchdog{
		logger:    logging.NewModuleLogger("watchdog"),
		processes: make(map[IDEType]*WatchedProcess),
		stopCh:    make(chan struct{}),
	}
	w.start()
	return w
}

// Watch registers a process for monitoring
func (w *Watchdog) Watch(ide IDEType, pid int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.processes[ide] = &WatchedProcess{
		IDE:       ide,
		PID:       pid,
		StartedAt: time.Now(),
		alive:     true,
	}
	w.logger.Info("Watchdog started for %s (PID %d)", ide, pid)
}

// Stop stops the watchdog
func (w *Watchdog) Stop() {
	close(w.stopCh)
	w.wg.Wait()
}

func (w *Watchdog) start() {
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-w.stopCh:
				return
			case <-ticker.C:
				w.checkProcesses()
			}
		}
	}()
}

func (w *Watchdog) checkProcesses() {
	w.mu.Lock()
	defer w.mu.Unlock()
	for ide, proc := range w.processes {
		if !proc.alive {
			continue
		}
		// On Windows, FindProcess always succeeds; use os.Process.Signal(0) to check
		// For simplicity, we assume process is alive unless we detect exit
		_ = ide // Placeholder for actual process health check
	}
}