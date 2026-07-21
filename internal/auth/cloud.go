package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"tidepool/internal/account"
	"tidepool/internal/config"
	"tidepool/internal/logging"
)

// CloudAuth handles cloud pool authentication and account fetching
type CloudAuth struct {
	authInfo *config.AuthInfo
	logger   *logging.ModuleLogger
	client   *http.Client
	baseURL  string
}

// Ensure CloudAuth implements CloudAuthProvider
var _ account.CloudAuthProvider = (*CloudAuth)(nil)

// NewCloudAuth creates a new cloud auth client
func NewCloudAuth(authInfo *config.AuthInfo) *CloudAuth {
	return &CloudAuth{
		authInfo: authInfo,
		logger:   logging.NewModuleLogger("auth"),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL: "https://center.qoder.sh/api/v1",
	}
}

// FetchNewAccount fetches a new account from the cloud pool
func (c *CloudAuth) FetchNewAccount(ideType string) (*account.CloudAccount, error) {
	url := fmt.Sprintf("%s/pool/fetch?type=%s", c.baseURL, ideType)

	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return nil, err
	}
	c.setAuthHeader(req)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloud fetch failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("cloud fetch error %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Email string `json:"email"`
		Token string `json:"token"`
		Used  int    `json:"used"`
		Total int    `json:"total"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &account.CloudAccount{
		Email: result.Email,
		Token: result.Token,
		Used:  result.Used,
		Total: result.Total,
	}, nil
}

// SyncQuota syncs account quota from cloud
func (c *CloudAuth) SyncQuota(email string) (int, int, error) {
	url := fmt.Sprintf("%s/pool/quota?email=%s", c.baseURL, email)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, 0, err
	}
	c.setAuthHeader(req)

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	var result struct {
		Used  int `json:"used"`
		Total int `json:"total"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, 0, err
	}

	return result.Used, result.Total, nil
}

// ReportExhausted reports an exhausted account to the cloud
func (c *CloudAuth) ReportExhausted(email string) error {
	url := fmt.Sprintf("%s/pool/report?email=%s&status=exhausted", c.baseURL, email)
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return err
	}
	c.setAuthHeader(req)
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// ValidateToken checks if the local JWT token is still valid
func (c *CloudAuth) ValidateToken() bool {
	jwtMgr := NewJWTManager()
	return !jwtMgr.IsExpired(c.authInfo.Token)
}

func (c *CloudAuth) setAuthHeader(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.authInfo.Token)
	req.Header.Set("Content-Type", "application/json")
}