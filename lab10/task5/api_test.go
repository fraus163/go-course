package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPublicRoute(t *testing.T) {
	router := SetupRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/public", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
}

func TestLoginAndRoleBasedAccess(t *testing.T) {
	router := SetupRouter()

	// 1. Login as standard user (bob)
	loginBody, _ := json.Marshal(LoginRequest{Username: "bob", Password: "password123"})
	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(loginBody))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected login status 200, got %d", rr.Code)
	}

	var userLoginResp LoginResponse
	_ = json.NewDecoder(rr.Body).Decode(&userLoginResp)
	userToken := userLoginResp.Token
	if userToken == "" || userLoginResp.Role != RoleUser {
		t.Fatalf("expected valid user token and role 'user', got %v", userLoginResp)
	}

	// 2. User accesses /api/profile -> 200 OK
	req = httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 for user on /api/profile, got %d", rr.Code)
	}

	// 3. User attempts to access /api/admin/dashboard -> 403 Forbidden
	req = httptest.NewRequest(http.MethodGet, "/api/admin/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for non-admin user on /api/admin/dashboard, got %d", rr.Code)
	}

	// 4. Login as admin (alice)
	adminLoginBody, _ := json.Marshal(LoginRequest{Username: "alice", Password: "password123"})
	req = httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(adminLoginBody))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected admin login status 200, got %d", rr.Code)
	}

	var adminLoginResp LoginResponse
	_ = json.NewDecoder(rr.Body).Decode(&adminLoginResp)
	adminToken := adminLoginResp.Token

	// 5. Admin accesses /api/profile -> 200 OK
	req = httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 for admin on /api/profile, got %d", rr.Code)
	}

	// 6. Admin accesses /api/admin/dashboard -> 200 OK
	req = httptest.NewRequest(http.MethodGet, "/api/admin/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 OK for admin on /api/admin/dashboard, got %d", rr.Code)
	}
}

func TestInvalidAndExpiredTokens(t *testing.T) {
	router := SetupRouter()

	// 1. Missing Authorization header
	req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for missing token, got %d", rr.Code)
	}

	// 2. Corrupted token string
	req = httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	req.Header.Set("Authorization", "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.corrupted.payload")
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for corrupted token, got %d", rr.Code)
	}

	// 3. Expired token (issued with negative duration)
	expiredToken, err := GenerateJWT("charlie", RoleUser, -1*time.Minute)
	if err != nil {
		t.Fatalf("failed to create expired token: %v", err)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	req.Header.Set("Authorization", "Bearer "+expiredToken)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for expired token, got %d", rr.Code)
	}

	// 4. Invalid login credentials
	badLogin, _ := json.Marshal(LoginRequest{Username: "bob", Password: "wrong-password"})
	req = httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(badLogin))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for bad password, got %d", rr.Code)
	}
}
