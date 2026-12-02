package updater

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"tidepool/internal/logging"
)

const (
	CurrentVersion = "2.2.0"
	releasesURL    = "https://api.github.com/repos/FongKunm/tidepool-releases/releases/latest"
)

// Updater checks for and applies updates
type Updater struct {
	logger *logging.ModuleLogger
	client *http.Client
}

// ReleaseInfo contains GitHub release information
type ReleaseInfo struct {
	TagName string  `json:"tag_name"`
	Name    string  `json:"name"`
	Assets  []Asset `json:"assets"`
}

// Asset represents a downloadable release asset
type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

// NewUpdater creates a new updater
func NewUpdater() *Updater {
	return &Updater{
		logger: logging.NewModuleLogger("updater"),
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// CheckForUpdate checks if a newer version is available
func (u *Updater) CheckForUpdate() (*ReleaseInfo, bool, error) {
	req, err := http.NewRequest("GET", releasesURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := u.client.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("check update: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("GitHub API returned %d", resp.StatusCode)
	}

	var release ReleaseInfo
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, false, fmt.Errorf("decode release: %w", err)
	}

	latestVersion := strings.TrimPrefix(release.TagName, "v")
	if latestVersion > CurrentVersion {
		u.logger.Info("New version available: %s (current: %s)", latestVersion, CurrentVersion)
		return &release, true, nil
	}

	u.logger.Debug("Already on latest version: %s", CurrentVersion)
	return &release, false, nil
}

// DownloadUpdate downloads the appropriate binary for the current platform
func (u *Updater) DownloadUpdate(release *ReleaseInfo, destDir string) (string, error) {
	expectedName := fmt.Sprintf("tidepool-v%s-%s-%s.exe",
		strings.TrimPrefix(release.TagName, "v"), runtime.GOOS, runtime.GOARCH)

	var targetAsset *Asset
	for _, asset := range release.Assets {
		if asset.Name == expectedName {
			targetAsset = &asset
			break
		}
	}

	if targetAsset == nil {
		return "", fmt.Errorf("no matching asset found for %s/%s", runtime.GOOS, runtime.GOARCH)
	}

	u.logger.Info("Downloading %s (%d bytes)...", targetAsset.Name, targetAsset.Size)
	resp, err := u.client.Get(targetAsset.BrowserDownloadURL)
	if err != nil {
		return "", fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()

	destPath := filepath.Join(destDir, targetAsset.Name)
	f, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	written, err := io.Copy(f, resp.Body)
	if err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}

	u.logger.Info("Downloaded %s (%d bytes)", destPath, written)
	return destPath, nil
}

// GetCurrentVersion returns the current version string
func GetCurrentVersion() string {
	return CurrentVersion
}
