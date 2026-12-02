package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSessionAndCSRFProtection(t *testing.T) {
	store := NewSessionStore(30 * time.Minute)
	router := SetupRouter(store)

	// Step 1: Unauthenticated request should fail
	req := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated request, got %d", rr.Code)
	}

	// Step 2: Login
	loginBody, _ := json.Marshal(LoginRequest{Username: "alice", Password: "secret123"})
	req = httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(loginBody))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected login status 200, got %d", rr.Code)
	}

	cookies := rr.Result().Cookies()
	var sessionCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == SessionCookieName {
			sessionCookie = c
			break
		}
	}
	if sessionCookie == nil || sessionCookie.Value == "" {
		t.Fatalf("session cookie was not set")
	}
	if !sessionCookie.HttpOnly {
		t.Errorf("session cookie should have HttpOnly=true")
	}

	var loginResp APIResponse
	_ = json.NewDecoder(rr.Body).Decode(&loginResp)
	dataMap, ok := loginResp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("invalid login response data: %v", loginResp)
	}
	csrfToken, ok := dataMap["csrf_token"].(string)
	if !ok || csrfToken == "" {
		t.Fatalf("csrf_token missing from login response")
	}

	// Step 3: GET /api/session with session cookie works
	req = httptest.NewRequest(http.MethodGet, "/api/session", nil)
	req.AddCookie(sessionCookie)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/session, got %d", rr.Code)
	}

	// Step 4: CSRF Attack simulation:
	// Attacker sends POST /api/user/transfer WITH victim's session cookie, but WITHOUT CSRF token
	transferBody, _ := json.Marshal(TransferRequest{ToAccount: "HACKER-ACCOUNT-404", Amount: 50000})
	req = httptest.NewRequest(http.MethodPost, "/api/user/transfer", bytes.NewReader(transferBody))
	req.AddCookie(sessionCookie) // Browser automatically sends cookie!
	// NO X-CSRF-Token header!
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Errorf("CSRF attack was NOT blocked! Expected status 403 Forbidden, got %d", rr.Code)
	}

	// Step 5: CSRF Attack with fake/forged token
	req = httptest.NewRequest(http.MethodPost, "/api/user/transfer", bytes.NewReader(transferBody))
	req.AddCookie(sessionCookie)
	req.Header.Set(CSRFHeaderName, "fake-attacker-csrf-token-12345")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Errorf("Forged CSRF token was NOT blocked! Expected 403 Forbidden, got %d", rr.Code)
	}

	// Step 6: Legitimate client with valid session cookie AND valid X-CSRF-Token
	req = httptest.NewRequest(http.MethodPost, "/api/user/transfer", bytes.NewReader(transferBody))
	req.AddCookie(sessionCookie)
	req.Header.Set(CSRFHeaderName, csrfToken)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Legitimate transfer failed! Expected 200, got %d (body: %s)", rr.Code, rr.Body.String())
	}

	// Step 7: Logout
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/logout", nil)
	logoutReq.AddCookie(sessionCookie)
	logoutReq.Header.Set(CSRFHeaderName, csrfToken)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, logoutReq)

	if rr.Code != http.StatusOK {
		t.Fatalf("Logout failed! Expected 200, got %d", rr.Code)
	}

	// Subsequent request after logout should fail with 401
	req = httptest.NewRequest(http.MethodGet, "/api/session", nil)
	req.AddCookie(sessionCookie)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("Session should be invalid after logout, got status %d", rr.Code)
	}
}

func TestSessionExpiration(t *testing.T) {
	// Store with 1 millisecond TTL
	store := NewSessionStore(1 * time.Millisecond)
	sess, err := store.CreateSession("bob")
	if err != nil {
		t.Fatalf("create session failed: %v", err)
	}

	time.Sleep(10 * time.Millisecond)

	_, ok := store.GetSession(sess.ID)
	if ok {
		t.Errorf("expected session to be expired")
	}
}
