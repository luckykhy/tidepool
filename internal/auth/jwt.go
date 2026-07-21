package auth

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"tidepool/internal/logging"
)

// JWTManager handles JWT token operations
type JWTManager struct {
	logger *logging.ModuleLogger
}

// TokenClaims represents JWT payload claims
type TokenClaims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	AppID    string `json:"app_id"`
	Exp      int64  `json:"exp"`
	Iat      int64  `json:"iat"`
}

// NewJWTManager creates a new JWT manager
func NewJWTManager() *JWTManager {
	return &JWTManager{
		logger: logging.NewModuleLogger("auth"),
	}
}

// ParseToken extracts claims from a JWT token without verifying signature
func (j *JWTManager) ParseToken(tokenStr string) (*TokenClaims, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT format: expected 3 parts, got %d", len(parts))
	}

	// Decode payload (part 2)
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decode payload: %w", err)
	}

	var claims TokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("parse claims: %w", err)
	}

	return &claims, nil
}

// IsExpired checks if the token has expired
func (j *JWTManager) IsExpired(tokenStr string) bool {
	claims, err := j.ParseToken(tokenStr)
	if err != nil {
		return true
	}
	if claims.Exp == 0 {
		return false
	}
	return time.Now().Unix() > claims.Exp
}

// GetExpiration returns the token expiration time
func (j *JWTManager) GetExpiration(tokenStr string) (time.Time, error) {
	claims, err := j.ParseToken(tokenStr)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(claims.Exp, 0), nil
}