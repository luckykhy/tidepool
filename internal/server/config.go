package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
)

type ServerConfig struct {
	Listen        string `json:"listen"`
	DBPath        string `json:"dbPath"`
	JWTSecret     string `json:"jwtSecret"`
	AdminUsername string `json:"adminUsername"`
	AdminPassword string `json:"adminPassword"`
}

func LoadServerConfig(path string) (*ServerConfig, error) {
	cfg := &ServerConfig{
		Listen:        ":8080",
		DBPath:        "./server.db",
		JWTSecret:     "",
		AdminUsername: "admin",
		AdminPassword: "admin123",
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg.JWTSecret = generateRandomHex(32)
			if writeErr := writeConfig(path, cfg); writeErr != nil {
				return nil, writeErr
			}
			return cfg, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	if cfg.JWTSecret == "" {
		cfg.JWTSecret = generateRandomHex(32)
		if writeErr := writeConfig(path, cfg); writeErr != nil {
			return nil, writeErr
		}
	}

	return cfg, nil
}

func writeConfig(path string, cfg *ServerConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func generateRandomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
func (c *ServerConfig) AdminCred() string {
	return c.AdminPassword
}
