package proxy

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tidepool/internal/logging"
)

// ClashClient integrates with Clash proxy API
type ClashClient struct {
	apiURL     string
	secret     string
	proxyGroup string
	enabled    bool
	logger     *logging.ModuleLogger
	client     *http.Client
}

// ClashProxy represents a proxy node from Clash
type ClashProxy struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Alive bool   `json:"alive"`
	Delay int    `json:"delay"`
}

// NewClashClient creates a Clash API client
func NewClashClient(apiURL, secret, proxyGroup string, enabled bool) *ClashClient {
	return &ClashClient{
		apiURL:     apiURL,
		secret:     secret,
		proxyGroup: proxyGroup,
		enabled:    enabled,
		logger:     logging.NewModuleLogger("clash"),
		client:     &http.Client{Timeout: 5 * time.Second},
	}
}

// IsEnabled returns whether Clash integration is active
func (c *ClashClient) IsEnabled() bool {
	return c.enabled
}

// GetProxyURL returns the HTTP proxy URL for Clash, or empty if disabled/unavailable
func (c *ClashClient) GetProxyURL() string {
	if !c.enabled {
		return ""
	}
	return fmt.Sprintf("http://%s", c.apiURL)
}

// HealthCheck checks if Clash API is reachable
func (c *ClashClient) HealthCheck() bool {
	if !c.enabled {
		return false
	}
	req, err := http.NewRequest("GET", fmt.Sprintf("http://%s", c.apiURL), nil)
	if err != nil {
		return false
	}
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		c.logger.Warn("Clash health check failed: %v", err)
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// GetProxies fetches available proxies from a proxy group
func (c *ClashClient) GetProxies() ([]ClashProxy, error) {
	if !c.enabled {
		return nil, fmt.Errorf("clash not enabled")
	}

	reqURL := fmt.Sprintf("http://%s/proxies/%s", c.apiURL, url.PathEscape(c.proxyGroup))
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch proxies: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result struct {
		All []string `json:"all"`
		Now string   `json:"now"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse proxies: %w", err)
	}

	proxies := make([]ClashProxy, len(result.All))
	for i, name := range result.All {
		proxies[i] = ClashProxy{Name: name, Alive: name == result.Now}
	}
	return proxies, nil
}

// SelectProxy switches Clash to use a specific proxy in the group
func (c *ClashClient) SelectProxy(proxyName string) error {
	if !c.enabled {
		return fmt.Errorf("clash not enabled")
	}

	reqURL := fmt.Sprintf("http://%s/proxies/%s", c.apiURL, url.PathEscape(c.proxyGroup))
	payload := fmt.Sprintf(`{"name":"%s"}`, proxyName)
	req, err := http.NewRequest("PUT", reqURL, strings.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("select proxy failed: status %d", resp.StatusCode)
	}
	c.logger.Info("Switched Clash proxy to: %s", proxyName)
	return nil
}
