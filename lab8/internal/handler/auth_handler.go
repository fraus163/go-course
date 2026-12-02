package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Session struct {
	Token     string    `json:"token"`
	Username  string    `json:"username"`
	ExpiresAt time.Time `json:"expires_at"`
}

type AuthHandler struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		sessions: make(map[string]*Session),
	}
}

func (h *AuthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /auth/login", h.Login)
	mux.HandleFunc("POST /auth/logout", h.Logout)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid JSON payload", nil)
		return
	}

	username := strings.TrimSpace(req.Username)
	if username == "" {
		RespondError(w, http.StatusUnprocessableEntity, "Validation error", map[string]string{
			"username": "Username is required",
		})
		return
	}

	tokenBytes := make([]byte, 24)
	if _, err := rand.Read(tokenBytes); err != nil {
		RespondError(w, http.StatusInternalServerError, "Failed to generate session token", nil)
		return
	}
	token := hex.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(24 * time.Hour)

	h.mu.Lock()
	h.sessions[token] = &Session{
		Token:     token,
		Username:  username,
		ExpiresAt: expiresAt,
	}
	h.mu.Unlock()

	RespondJSON(w, http.StatusOK, map[string]any{
		"token":      token,
		"token_type": "Bearer",
		"expires_at": expiresAt.Format(time.RFC3339),
		"username":   username,
		"role":       "user",
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	token := ""
	authHeader := r.Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		token = strings.TrimPrefix(authHeader, "Bearer ")
	} else if t := r.Header.Get("X-Session-Token"); t != "" {
		token = t
	}

	if token != "" {
		h.mu.Lock()
		delete(h.sessions, token)
		h.mu.Unlock()
	}

	RespondJSON(w, http.StatusOK, map[string]string{
		"message": "Logged out successfully",
	})
}
