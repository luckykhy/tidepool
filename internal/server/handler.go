package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	store *Store
	jwt   *JWTSigner
	webFS http.FileSystem
}

func NewHandler(store *Store, jwt *JWTSigner, webFS http.FileSystem) *Handler {
	return &Handler{store: store, jwt: jwt, webFS: webFS}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/login", h.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/register", h.adminMiddleware(h.handleRegister))
	mux.HandleFunc("POST /api/v1/pool/fetch", h.authMiddleware(h.handleFetch))
	mux.HandleFunc("GET /api/v1/pool/quota", h.authMiddleware(h.handleQuota))
	mux.HandleFunc("POST /api/v1/pool/report", h.authMiddleware(h.handleReport))
	mux.HandleFunc("GET /api/v1/admin/accounts", h.adminMiddleware(h.handleListAccounts))
	mux.HandleFunc("POST /api/v1/admin/accounts", h.adminMiddleware(h.handleAddAccount))
	mux.HandleFunc("DELETE /api/v1/admin/accounts", h.adminMiddleware(h.handleDeleteAccount))
	mux.HandleFunc("GET /api/v1/admin/stats", h.adminMiddleware(h.handleStats))
	mux.HandleFunc("GET /api/v1/admin/audit", h.adminMiddleware(h.handleAudit))
	mux.HandleFunc("GET /api/v1/admin/users", h.adminMiddleware(h.handleListUsers))
	if h.webFS != nil {
		mux.Handle("GET /", http.FileServer(h.webFS))
	} else {
		mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, "<html><body><h1>Tidepool Server</h1></body></html>")
		})
	}
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	user, err := h.store.GetUserByUsername(req.Username)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	if user == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}
	token, err := h.jwt.SignToken(user.ID, user.Username, "", user.Role, 24*time.Hour)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"token": token, "user_id": user.ID, "username": user.Username, "email": "", "role": user.Role,
	})
}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if req.Username == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username and password required"})
		return
	}
	if req.Role == "" { req.Role = "user" }
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
		return
	}
	if err := h.store.CreateUser(req.Username, string(hash), req.Role, 50); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "user already exists or creation failed: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleFetch(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(userClaimsKey).(*Claims)
	ideType := r.URL.Query().Get("type")
	if ideType == "" { ideType = "default" }
	ideType = normalizeIDEType(ideType)
	today := time.Now().Format("2006-01-02")
	count, err := h.store.GetUserDailyAllocCount(claims.UserID, today)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to check quota"})
		return
	}
	user, err := h.store.GetUserByUsername(claims.Username)
	if err != nil || user == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get user info"})
		return
	}
	if count >= user.DailyQuota {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "daily quota exceeded"})
		return
	}
	account, err := h.store.AllocateAccount(ideType, claims.UserID)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "no available account: " + err.Error()})
		return
	}
	ip := getClientIP(r)
	_ = h.store.InsertAuditLog("fetch", claims.UserID, account.Email, ip, fmt.Sprintf("type=%s", ideType))
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"email": account.Email, "token": account.AccountToken, "used": account.UsedQuota, "total": account.TotalQuota,
	})
}

func (h *Handler) handleQuota(w http.ResponseWriter, r *http.Request) {
	ideType := r.URL.Query().Get("type")
	email := r.URL.Query().Get("email")
	if ideType == "" || email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type and email required"})
		return
	}
	ideType = normalizeIDEType(ideType)
	account, err := h.store.GetAccountByEmail(ideType, email)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	if account == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "account not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"used": account.UsedQuota, "total": account.TotalQuota})
}

func (h *Handler) handleReport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type   string `json:"type"`
		Email  string `json:"email"`
		Status string `json:"status"`
		Used   *int   `json:"used"`
		Total  *int   `json:"total"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	ideType := normalizeIDEType(req.Type)
	if req.Status != "" {
		if err := h.store.UpdateAccountStatus(ideType, req.Email, req.Status); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update status"})
			return
		}
	}
	if req.Used != nil && req.Total != nil {
		if err := h.store.UpdateAccountQuota(ideType, req.Email, *req.Used, *req.Total); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update quota"})
			return
		}
	}
	claims := r.Context().Value(userClaimsKey).(*Claims)
	ip := getClientIP(r)
	_ = h.store.InsertAuditLog("report", claims.UserID, req.Email, ip, fmt.Sprintf("status=%s", req.Status))
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleListAccounts(w http.ResponseWriter, r *http.Request) {
	ideType := r.URL.Query().Get("type")
	if ideType == "" { ideType = "default" }
	ideType = normalizeIDEType(ideType)
	accounts, err := h.store.ListAccounts(ideType)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	if accounts == nil { accounts = []PoolAccount{} }
	writeJSON(w, http.StatusOK, accounts)
}

func (h *Handler) handleAddAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type       string `json:"type"`
		Email      string `json:"email"`
		Token      string `json:"token"`
		TotalQuota int    `json:"total_quota"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	ideType := normalizeIDEType(req.Type)
	if req.TotalQuota <= 0 { req.TotalQuota = 100 }
	if err := h.store.AddAccount(ideType, req.Email, req.Token, req.TotalQuota); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "failed to add account: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type  string `json:"type"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	ideType := normalizeIDEType(req.Type)
	if err := h.store.DeleteAccount(ideType, req.Email); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete account"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleStats(w http.ResponseWriter, r *http.Request) {
	ideType := r.URL.Query().Get("type")
	if ideType == "" { ideType = "default" }
	ideType = normalizeIDEType(ideType)
	total, active, exhausted, banned, err := h.store.GetPoolStats(ideType)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"type": ideType, "total": total, "active": active, "exhausted": exhausted, "banned": banned,
	})
}

func (h *Handler) handleAudit(w http.ResponseWriter, r *http.Request) {
	logs, err := h.store.ListAuditLogs(100)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	if logs == nil { logs = []AuditLog{} }
	writeJSON(w, http.StatusOK, logs)
}

func (h *Handler) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.ListUsers()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	if users == nil { users = []User{} }
	writeJSON(w, http.StatusOK, users)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func normalizeIDEType(ideType string) string {
	ideType = strings.TrimSuffix(ideType, "_accounts")
	if ideType == "" { ideType = "default" }
	return ideType
}

func getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.SplitN(xff, ",", 2)
		return strings.TrimSpace(parts[0])
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	addr := r.RemoteAddr
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		return addr[:idx]
	}
	return addr
}
