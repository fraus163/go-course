package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"lab8/internal/handler"
	"lab8/internal/model"
	"lab8/internal/repository"
	"lab8/internal/service"
)

func setupTestServer(t *testing.T) (http.Handler, repository.UserRepository, func()) {
	t.Helper()

	tempDir, err := os.MkdirTemp("", "lab8_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	dbPath := filepath.Join(tempDir, "test.db")

	repo, err := repository.NewSQLRepository("sqlite", dbPath)
	if err != nil {
		t.Fatalf("failed to create sql repo: %v", err)
	}

	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	cleanup := func() {
		_ = repo.Close()
		_ = os.RemoveAll(tempDir)
	}

	return mux, repo, cleanup
}

func TestUserAPI_Lifecycle(t *testing.T) {
	router, _, cleanup := setupTestServer(t)
	defer cleanup()

	var createdID int64

	// 1. POST /users - Success
	t.Run("POST /users - Success", func(t *testing.T) {
		body := `{"name":"Alice","email":"alice@example.com","age":25}`
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Fatalf("expected status 201 Created, got %d: %s", rr.Code, rr.Body.String())
		}

		var u model.User
		if err := json.Unmarshal(rr.Body.Bytes(), &u); err != nil {
			t.Fatalf("failed to parse json response: %v", err)
		}

		if u.ID <= 0 || u.Name != "Alice" || u.Email != "alice@example.com" || u.Age != 25 {
			t.Fatalf("unexpected user response: %+v", u)
		}
		createdID = u.ID
	})

	// 2. POST /users - Conflict Email
	t.Run("POST /users - Conflict (Duplicate Email)", func(t *testing.T) {
		body := `{"name":"Another Alice","email":"alice@example.com","age":30}`
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusConflict {
			t.Fatalf("expected status 409 Conflict, got %d: %s", rr.Code, rr.Body.String())
		}
	})

	// 3. POST /users - Validation Failure
	t.Run("POST /users - Validation Error", func(t *testing.T) {
		body := `{"name":"","email":"invalid-mail","age":-10}`
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusUnprocessableEntity {
			t.Fatalf("expected 422 Unprocessable Entity, got %d: %s", rr.Code, rr.Body.String())
		}
	})

	// 4. GET /users/{id} - Success
	t.Run("GET /users/{id} - Success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d", createdID), nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", rr.Code, rr.Body.String())
		}

		var u model.User
		if err := json.Unmarshal(rr.Body.Bytes(), &u); err != nil {
			t.Fatalf("failed to decode user: %v", err)
		}

		if u.ID != createdID || u.Name != "Alice" {
			t.Fatalf("got unexpected user: %+v", u)
		}
	})

	// 5. GET /users/{id} - Not Found
	t.Run("GET /users/{id} - Not Found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users/99999", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Fatalf("expected 404 Not Found, got %d: %s", rr.Code, rr.Body.String())
		}
	})

	// 6. PUT /users/{id} - Success
	t.Run("PUT /users/{id} - Success", func(t *testing.T) {
		body := `{"name":"Alice Wonderland","age":26}`
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/users/%d", createdID), bytes.NewBufferString(body))
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", rr.Code, rr.Body.String())
		}

		var u model.User
		if err := json.Unmarshal(rr.Body.Bytes(), &u); err != nil {
			t.Fatalf("failed to decode: %v", err)
		}

		if u.Name != "Alice Wonderland" || u.Age != 26 || u.Email != "alice@example.com" {
			t.Fatalf("user was not properly updated: %+v", u)
		}
	})

	// 7. DELETE /users/{id} - Success
	t.Run("DELETE /users/{id} - Success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/users/%d", createdID), nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", rr.Code, rr.Body.String())
		}
	})

	// 8. DELETE /users/{id} - Not Found (already deleted)
	t.Run("DELETE /users/{id} - Not Found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/users/%d", createdID), nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Fatalf("expected 404 Not Found, got %d: %s", rr.Code, rr.Body.String())
		}
	})
}

func TestUserAPI_PaginationAndFiltering(t *testing.T) {
	router, repo, cleanup := setupTestServer(t)
	defer cleanup()

	ctx := context.Background()

	// Seed multiple users
	testUsers := []struct {
		name  string
		email string
		age   int
	}{
		{"User Alpha", "alpha@example.com", 20},
		{"User Beta", "beta@example.com", 25},
		{"User Gamma", "gamma@example.com", 30},
		{"Bob Alpha", "bob@example.com", 35},
		{"Charlie Delta", "charlie@example.com", 40},
	}

	for _, u := range testUsers {
		user := &model.User{Name: u.name, Email: u.email, Age: u.age}
		if err := repo.Create(ctx, user); err != nil {
			t.Fatalf("failed to seed user: %v", err)
		}
	}

	// 1. Pagination: page 1 limit 2
	t.Run("Pagination: page 1 limit 2", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users?page=1&limit=2", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rr.Code)
		}

		var resp model.PaginatedResponse[model.User]
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if resp.Total != 5 || len(resp.Data) != 2 || resp.Page != 1 || resp.Limit != 2 || resp.TotalPages != 3 {
			t.Fatalf("unexpected pagination result: %+v", resp)
		}
	})

	// 2. Pagination: page 3 limit 2 (last page, 1 item)
	t.Run("Pagination: page 3 limit 2", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users?page=3&limit=2", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		var resp model.PaginatedResponse[model.User]
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if len(resp.Data) != 1 {
			t.Fatalf("expected 1 item on page 3, got %d", len(resp.Data))
		}
	})

	// 3. Filter by name
	t.Run("Filter by name", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users?name=Alpha", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		var resp model.PaginatedResponse[model.User]
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if resp.Total != 2 {
			t.Fatalf("expected 2 users with 'Alpha', got %d", resp.Total)
		}
	})

	// 4. Filter by age range
	t.Run("Filter by min_age and max_age", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users?min_age=25&max_age=35", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		var resp model.PaginatedResponse[model.User]
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		// Ages 25, 30, 35 -> total 3 users
		if resp.Total != 3 {
			t.Fatalf("expected 3 users with age 25..35, got %d", resp.Total)
		}
	})

	// 5. Filter invalid query parameter
	t.Run("Filter invalid age param", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users?age=notanumber", nil)
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", rr.Code)
		}
	})
}
