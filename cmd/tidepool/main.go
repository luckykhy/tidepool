package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"tidepool/internal/account"
	"tidepool/internal/auth"
	"tidepool/internal/config"
	"tidepool/internal/db"
	"tidepool/internal/launcher"
	"tidepool/internal/logging"
	"tidepool/internal/proxy"
)

func main() {
	// Recover from panics to prevent flash-close on Windows
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "\n[FATAL] %v\n", r)
			waitForEnter()
		}
	}()

	// Parse command line flags
	ideFlag := flag.String("ide", "", "Launch specific IDE (kiro|qoder|windsurf|cursor)")
	noIDE := flag.Bool("no-ide", true, "Don't launch any IDE, proxy only")
	flag.Parse()

	// Banner
	fmt.Println("Tidepool v2.2.0")
	fmt.Println("====================")

	// Load config
	settings, err := config.LoadSettings()
	if err != nil {
		exitWithPause(1, fmt.Sprintf("Error loading settings: %v", err))
		return
	}

	authInfo, err := config.LoadAuth()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not load auth: %v\n", err)
	}

	// Initialize logger
	appLogger := logging.NewModuleLogger("app")
	appLogger.Info("Tidepool v2.2.0 starting...")

	// Initialize database
	dataDir, err := config.GetDataDir()
	if err != nil {
		exitWithPause(1, fmt.Sprintf("Failed to get data dir: %v", err))
		return
	}
	dbPath := filepath.Join(dataDir, "accounts.db")
	database, err := db.NewDatabase(dbPath)
	if err != nil {
		exitWithPause(1, fmt.Sprintf("Failed to open database: %v", err))
		return
	}
	defer database.Close()
	appLogger.Info("Database opened: %s", dbPath)

	// Determine account table based on target
	table := resolveAccountTable(settings.QoderTarget)

	// Initialize account manager
	accountMgr := account.NewManager(database, table)
	if err := accountMgr.LoadInitialAccount(); err != nil {
		appLogger.Warn("No initial account loaded: %v", err)
	}

	// Cloud auth
	var cloudAuth *auth.CloudAuth
	if authInfo != nil {
		cloudAuth = auth.NewCloudAuth(authInfo)
		if cloudAuth.ValidateToken() {
			appLogger.Info("Cloud token valid")
		} else {
			appLogger.Warn("Cloud token expired or invalid")
		}
	}

	// Rotation engine
	rotation := account.NewRotationEngine(accountMgr, 40)
	if cloudAuth != nil {
		rotation.SetCloudAuth(cloudAuth)
	}

	// Print current account
	if current := accountMgr.GetCurrentAccount(); current != nil {
		appLogger.Info("Cloud mode started: %s", maskEmail(current.Email))
	}

	// Start proxy server
	proxyServer := proxy.NewProxyServer(settings, accountMgr.GetCurrentToken)
	go func() {
		if err := proxyServer.Start(); err != nil {
			appLogger.Error("Proxy server error: %v", err)
		}
	}()
	appLogger.Info("Proxy server started on port %d", settings.ProxyPort)

	// Optional: launch IDE
	var watchdog *launcher.Watchdog
	if !*noIDE || *ideFlag != "" {
		if len(settings.IDEPaths) == 0 {
			appLogger.Info("No IDE paths configured in settings.json, skipping IDE launch")
		} else {
			ideLauncher := launcher.NewIDELauncher(settings)
			watchdog = launcher.NewWatchdog()

			ideType := launcher.IDEType(*ideFlag)
			if ideType != "" {
				proc, launchErr := ideLauncher.LaunchWithProxy(ideType, settings.ProxyPort)
				if launchErr != nil {
					appLogger.Error("Failed to launch %s: %v", ideType, launchErr)
				} else {
					watchdog.Watch(ideType, proc.Pid)
					appLogger.Info("%s launched successfully", ideType)
				}
			}
		}
	}

	// Wait for shutdown signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	// Graceful shutdown
	appLogger.Info("Shutting down...")
	proxyServer.Stop()
	if watchdog != nil {
		watchdog.Stop()
	}
	database.Close()
	appLogger.Info("Tidepool stopped. Goodbye!")

	// Keep rotation reference to avoid unused import
	_ = rotation
}

// exitWithPause prints an error message and waits for user input before exiting.
// This prevents the console window from closing immediately on Windows.
func exitWithPause(code int, msg string) {
	if msg != "" {
		fmt.Fprintf(os.Stderr, "\n[ERROR] %s\n", msg)
	}
	waitForEnter()
	os.Exit(code)
}

// waitForEnter waits for the user to press Enter.
func waitForEnter() {
	fmt.Println("\nPress Enter to exit... / 按回车键退出...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func resolveAccountTable(target string) db.AccountTable {
	switch strings.ToLower(target) {
	case "kiro":
		return db.TableKiro
	case "qoder":
		return db.TableQoder
	case "windsurf":
		return db.TableWindsurf
	case "cursor":
		return db.TableCursor
	case "warp":
		return db.TableWarp
	default:
		return db.TableQoder
	}
}

func maskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}
	name := parts[0]
	if len(name) <= 2 {
		return name[:1] + "***@" + parts[1]
	}
	return name[:1] + "***" + name[len(name)-1:] + "@" + parts[1]
}
