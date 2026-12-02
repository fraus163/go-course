package model

import "time"

// LoginRequest is the payload sent to obtain a session token.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse is the response returned upon successful login.
type LoginResponse struct {
	Token     string    `json:"token"`
	TokenType string    `json:"token_type"`
	ExpiresAt time.Time `json:"expires_at"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
}

// SessionInfo holds the persistent session metadata.
type SessionInfo struct {
	Token     string    `json:"token"`
	Username  string    `json:"username"`
	ServerURL string    `json:"server_url"`
	LoggedAt  time.Time `json:"logged_at"`
	ExpiresAt time.Time `json:"expires_at"`
}
