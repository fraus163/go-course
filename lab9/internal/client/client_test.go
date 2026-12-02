package client_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"lab9/internal/client"
	"lab9/internal/model"
)

type mockServer struct {
	mu          sync.RWMutex
	users       map[int64]*model.User
	emails      map[string]int64
	nextID      int64
	requireAuth bool
}

func newMockServer(requireAuth bool) *mockServer {
	m := &mockServer{
		users:       make(map[int64]*model.User),
		emails:      make(map[string]int64),
		nextID:      1,
		requireAuth: requireAuth,
	}
	now := time.Now()
	seed := []struct {
		name  string
		email string
		age   int
	}{
		{"Иван Иванов", "ivan@example.com", 25},
		{"Анна Смирнова", "anna@example.com", 30},
	}
	for _, item := range seed {
		u := &model.User{
			ID:        m.nextID,
			Name:      item.name,
			Email:     item.email,
			Age:       item.age,
			CreatedAt: now,
			UpdatedAt: now,
		}
		m.users[u.ID] = u
		m.emails[item.email] = u.ID
		m.nextID++
	}
	return m
}

func (m *mockServer) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "UP", "driver": "sqlite"})
	})

	mux.HandleFunc("POST /auth/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var req model.LoginRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		_ = json.NewEncoder(w).Encode(model.LoginResponse{
			Token:     "test-token-xyz-123",
			TokenType: "Bearer",
			ExpiresAt: time.Now().Add(24 * time.Hour),
			Username:  req.Username,
			Role:      "user",
		})
	})

	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		if m.requireAuth && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		m.mu.RLock()
		defer m.mu.RUnlock()

		var list []model.User
		nameFilter := strings.ToLower(r.URL.Query().Get("name"))
		for _, u := range m.users {
			if nameFilter != "" && !strings.Contains(strings.ToLower(u.Name), nameFilter) {
				continue
			}
			list = append(list, *u)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(model.PaginatedResponse[model.User]{
			Data:       list,
			Total:      int64(len(list)),
			Page:       1,
			Limit:      10,
			TotalPages: 1,
		})
	})

	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		if m.requireAuth && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		m.mu.RLock()
		u, ok := m.users[id]
		m.mu.RUnlock()
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	})

	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		if m.requireAuth && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var req model.CreateUserRequest
		_ = json.NewDecoder(r.Body).Decode(&req)

		if req.Name == "" || req.Age <= 0 {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_ = json.NewEncoder(w).Encode(model.APIError{
				Code:     422,
				ErrorMsg: "Validation error",
				Details:  map[string]string{"name": "required", "age": "must be > 0"},
			})
			return
		}

		m.mu.Lock()
		defer m.mu.Unlock()
		if _, exists := m.emails[req.Email]; exists {
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(model.APIError{
				Code:     409,
				ErrorMsg: "Email already exists",
			})
			return
		}

		now := time.Now()
		u := &model.User{
			ID:        m.nextID,
			Name:      req.Name,
			Email:     req.Email,
			Age:       req.Age,
			CreatedAt: now,
			UpdatedAt: now,
		}
		m.users[u.ID] = u
		m.emails[u.Email] = u.ID
		m.nextID++

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(u)
	})

	mux.HandleFunc("PUT /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		if m.requireAuth && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		var req model.UpdateUserRequest
		_ = json.NewDecoder(r.Body).Decode(&req)

		m.mu.Lock()
		defer m.mu.Unlock()
		u, ok := m.users[id]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if req.Name != nil {
			u.Name = *req.Name
		}
		if req.Age != nil {
			u.Age = *req.Age
		}
		u.UpdatedAt = time.Now()

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	})

	mux.HandleFunc("DELETE /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		if m.requireAuth && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		m.mu.Lock()
		defer m.mu.Unlock()
		u, ok := m.users[id]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		delete(m.emails, u.Email)
		delete(m.users, id)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "User deleted successfully"})
	})

	return mux
}

func setupTestServer(requireAuth bool) (*httptest.Server, *client.Client) {
	mock := newMockServer(requireAuth)
	ts := httptest.NewServer(mock.Handler())

	c, err := client.New(client.Config{
		BaseURL:      ts.URL,
		Timeout:      5 * time.Second,
		SessionStore: client.NewMemorySessionStore(),
		ClientID:     "test-client-1",
	})
	if err != nil {
		panic(err)
	}

	return ts, c
}

func TestHealthCheck(t *testing.T) {
	ts, c := setupTestServer(false)
	defer ts.Close()

	ctx := context.Background()
	res, err := c.Health(ctx)
	if err != nil {
		t.Fatalf("Health check failed: %v", err)
	}

	if res["status"] != "UP" {
		t.Errorf("expected status 'UP', got %v", res["status"])
	}
}

func TestLoginAndSessionPersistence(t *testing.T) {
	ts, c := setupTestServer(false)
	defer ts.Close()

	ctx := context.Background()

	// Initial state: not authenticated
	if c.IsAuthenticated() {
		t.Errorf("expected not authenticated initially")
	}

	// Login
	resp, err := c.Login(ctx, "testuser", "secret")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if resp.Token == "" {
		t.Fatalf("expected non-empty token")
	}
	if !c.IsAuthenticated() {
		t.Errorf("client should be authenticated after login")
	}

	sess := c.Session()
	if sess == nil || sess.Token != resp.Token {
		t.Errorf("stored session does not match login response")
	}

	// Logout
	if err := c.Logout(ctx); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
	if c.IsAuthenticated() {
		t.Errorf("client should not be authenticated after logout")
	}
}

func TestUserCRUDLifecycle(t *testing.T) {
	ts, c := setupTestServer(false)
	defer ts.Close()

	ctx := context.Background()

	// 1. Create User
	newUser := model.CreateUserRequest{
		Name:  "Тестовый Пользователь",
		Email: "tester@example.com",
		Age:   27,
	}

	created, err := c.CreateUser(ctx, newUser)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	if created.ID <= 0 {
		t.Errorf("expected valid ID > 0, got %d", created.ID)
	}
	if created.Name != newUser.Name {
		t.Errorf("expected name %q, got %q", newUser.Name, created.Name)
	}
	if created.Email != newUser.Email {
		t.Errorf("expected email %q, got %q", newUser.Email, created.Email)
	}

	// 2. Get User by ID
	fetched, err := c.GetUser(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}
	if fetched.ID != created.ID || fetched.Email != created.Email {
		t.Errorf("fetched user mismatch: %+v vs %+v", fetched, created)
	}

	// 3. Update User
	updatedName := "Обновленный Пользователь"
	updatedAge := 28
	updated, err := c.UpdateUser(ctx, created.ID, model.UpdateUserRequest{
		Name: &updatedName,
		Age:  &updatedAge,
	})
	if err != nil {
		t.Fatalf("UpdateUser failed: %v", err)
	}
	if updated.Name != updatedName || updated.Age != updatedAge {
		t.Errorf("updated fields mismatch: name=%q, age=%d", updated.Name, updated.Age)
	}

	// 4. List Users with filter
	listResp, err := c.ListUsers(ctx, model.UserFilter{Name: "Обновленный"}, model.Pagination{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("ListUsers failed: %v", err)
	}
	if len(listResp.Data) == 0 {
		t.Fatalf("expected at least 1 user in search results")
	}

	// 5. Delete User
	if err := c.DeleteUser(ctx, created.ID); err != nil {
		t.Fatalf("DeleteUser failed: %v", err)
	}

	// 6. Verify Delete (should return 404 / ErrNotFound)
	_, err = c.GetUser(ctx, created.ID)
	if err == nil {
		t.Fatalf("expected error when fetching deleted user, got nil")
	}
}

func TestErrorHandling(t *testing.T) {
	ts, c := setupTestServer(false)
	defer ts.Close()

	ctx := context.Background()

	// 1. Validation error on Create (empty name, invalid age)
	_, err := c.CreateUser(ctx, model.CreateUserRequest{
		Name:  "",
		Email: "tester@test.com",
		Age:   -1,
	})
	if err == nil {
		t.Fatalf("expected validation error, got nil")
	}
	apiErr, ok := err.(*model.APIError)
	if !ok {
		t.Fatalf("expected *model.APIError, got %T: %v", err, err)
	}
	if apiErr.Code != 422 {
		t.Errorf("expected HTTP 422 Unprocessable Entity, got %d", apiErr.Code)
	}
	if len(apiErr.Details) == 0 {
		t.Errorf("expected validation details in error")
	}

	// 2. Email conflict (409 Conflict)
	firstUser := model.CreateUserRequest{
		Name:  "User One",
		Email: "unique@test.com",
		Age:   30,
	}
	_, err = c.CreateUser(ctx, firstUser)
	if err != nil {
		t.Fatalf("failed to create first user: %v", err)
	}

	// Create with duplicate email
	_, err = c.CreateUser(ctx, model.CreateUserRequest{
		Name:  "User Two",
		Email: "unique@test.com",
		Age:   31,
	})
	if err == nil {
		t.Fatalf("expected duplicate email conflict error")
	}
	conflictErr, ok := err.(*model.APIError)
	if !ok || conflictErr.Code != 409 {
		t.Errorf("expected 409 Conflict error, got %v", err)
	}

	// 3. User Not Found (404)
	_, err = c.GetUser(ctx, 999999)
	if err == nil {
		t.Fatalf("expected not found error for ID 999999")
	}
}

func TestAuthorizationEnforcement(t *testing.T) {
	ts, c := setupTestServer(true)
	defer ts.Close()

	ctx := context.Background()

	// Request without token should fail with 401
	_, err := c.ListUsers(ctx, model.UserFilter{}, model.Pagination{Page: 1, Limit: 10})
	if err == nil {
		t.Fatalf("expected 401 Unauthorized without token")
	}

	// Login to get token
	_, err = c.Login(ctx, "admin", "password123")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	// Now requests should succeed
	users, err := c.ListUsers(ctx, model.UserFilter{}, model.Pagination{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("ListUsers failed with authenticated client: %v", err)
	}
	if users.Total <= 0 {
		t.Errorf("expected users in response")
	}
}

func TestConcurrentMultiClient(t *testing.T) {
	ts, _ := setupTestServer(true)
	defer ts.Close()

	const numWorkers = 10
	const opsPerWorker = 5

	var wg sync.WaitGroup
	errChan := make(chan error, numWorkers*opsPerWorker)

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		workerID := i

		go func(wid int) {
			defer wg.Done()

			workerClient, err := client.New(client.Config{
				BaseURL:      ts.URL,
				Timeout:      10 * time.Second,
				SessionStore: client.NewMemorySessionStore(),
				ClientID:     fmt.Sprintf("worker-%d", wid),
			})
			if err != nil {
				errChan <- err
				return
			}

			ctx := context.Background()
			_, err = workerClient.Login(ctx, fmt.Sprintf("user_%d", wid), "pass")
			if err != nil {
				errChan <- fmt.Errorf("worker %d login error: %w", wid, err)
				return
			}

			for op := 0; op < opsPerWorker; op++ {
				u, err := workerClient.CreateUser(ctx, model.CreateUserRequest{
					Name:  fmt.Sprintf("Worker User %d-%d", wid, op),
					Email: fmt.Sprintf("worker_%d_%d_%d@test.com", wid, op, time.Now().UnixNano()%1000000),
					Age:   20 + op,
				})
				if err != nil {
					errChan <- fmt.Errorf("worker %d create error: %w", wid, err)
					return
				}

				_, err = workerClient.GetUser(ctx, u.ID)
				if err != nil {
					errChan <- fmt.Errorf("worker %d get error: %w", wid, err)
					return
				}

				_, err = workerClient.ListUsers(ctx, model.UserFilter{}, model.Pagination{Page: 1, Limit: 5})
				if err != nil {
					errChan <- fmt.Errorf("worker %d list error: %w", wid, err)
					return
				}
			}
		}(workerID)
	}

	wg.Wait()
	close(errChan)

	var errorsList []error
	for err := range errChan {
		errorsList = append(errorsList, err)
	}

	if len(errorsList) > 0 {
		t.Fatalf("Concurrent multi-client encountered %d errors: %v", len(errorsList), errorsList[0])
	}
}
