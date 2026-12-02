package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"sync"
	"time"
)

// Session represents an authenticated user's session
type Session struct {
	ID        string
	Username  string
	CSRFToken string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// SessionStore is a thread-safe in-memory session manager
type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	ttl      time.Duration
}

// NewSessionStore creates a new session store with specified TTL
func NewSessionStore(ttl time.Duration) *SessionStore {
	return &SessionStore{
		sessions: make(map[string]*Session),
		ttl:      ttl,
	}
}

func generateSecureToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CreateSession generates a new session and associated CSRF token
func (s *SessionStore) CreateSession(username string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sessionID, err := generateSecureToken(32)
	if err != nil {
		return nil, err
	}

	csrfToken, err := generateSecureToken(32)
	if err != nil {
		return nil, err
	}

	sess := &Session{
		ID:        sessionID,
		Username:  username,
		CSRFToken: csrfToken,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(s.ttl),
	}

	s.sessions[sessionID] = sess
	return sess, nil
}

// GetSession retrieves a valid, non-expired session by ID
func (s *SessionStore) GetSession(sessionID string) (*Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sess, exists := s.sessions[sessionID]
	if !exists {
		return nil, false
	}

	if time.Now().After(sess.ExpiresAt) {
		return nil, false
	}

	return sess, true
}

// DeleteSession removes a session (logout)
func (s *SessionStore) DeleteSession(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
}

// ValidateCSRF checks if provided token matches the session CSRF token
func ValidateCSRF(sess *Session, providedToken string) bool {
	if sess == nil || providedToken == "" {
		return false
	}
	// Constant time comparison to prevent timing attacks
	return subtle.ConstantTimeCompare([]byte(sess.CSRFToken), []byte(providedToken)) == 1
}
