package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type contextKey string

const userContextKey contextKey = "currentUser"

// User represents a user account
type User struct {
	Username string
	Password string
	Role     string
}

// In-memory demo users
var usersDB = map[string]User{
	"alice": {Username: "alice", Password: "password123", Role: RoleAdmin},
	"bob":   {Username: "bob", Password: "password123", Role: RoleUser},
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// AuthMiddleware checks Authorization: Bearer <token>
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeJSON(w, http.StatusUnauthorized, APIResponse{
				Status:  "error",
				Message: "Требуется аутентификация: заголовок Authorization отсутствует",
			})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			writeJSON(w, http.StatusUnauthorized, APIResponse{
				Status:  "error",
				Message: "Неверный формат заголовка Authorization. Ожидается: Bearer <token>",
			})
			return
		}

		claims, err := ValidateJWT(parts[1])
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, APIResponse{
				Status:  "error",
				Message: "Невалидный или истёкший токен: " + err.Error(),
			})
			return
		}

		// Inject claims into context
		ctx := context.WithValue(r.Context(), userContextKey, claims)
		next(w, r.WithContext(ctx))
	}
}

// RequireRole checks that authenticated user has the required role
func RequireRole(requiredRole string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(userContextKey).(*CustomClaims)
		if !ok || claims == nil {
			writeJSON(w, http.StatusUnauthorized, APIResponse{
				Status:  "error",
				Message: "Пользователь не аутентифицирован",
			})
			return
		}

		if claims.Role != requiredRole {
			writeJSON(w, http.StatusForbidden, APIResponse{
				Status:  "forbidden",
				Message: "Доступ запрещён: требуется роль '" + requiredRole + "', ваша роль: '" + claims.Role + "'",
			})
			return
		}

		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(data)
}

// SetupRouter registers all routes for Task 5
func SetupRouter() http.Handler {
	mux := http.NewServeMux()

	// 1. Public route
	mux.HandleFunc("GET /api/public", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, APIResponse{
			Status:  "success",
			Message: "Это общедоступный ресурс, аутентификация не требуется.",
		})
	})

	// 2. Login route (issues JWT)
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, APIResponse{
				Status:  "error",
				Message: "Неверный формат JSON",
			})
			return
		}

		user, exists := usersDB[req.Username]
		if !exists || user.Password != req.Password {
			writeJSON(w, http.StatusUnauthorized, APIResponse{
				Status:  "error",
				Message: "Неверное имя пользователя или пароль",
			})
			return
		}

		// Generate token valid for 1 hour
		token, err := GenerateJWT(user.Username, user.Role, 1*time.Hour)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, APIResponse{
				Status:  "error",
				Message: "Ошибка создания токена",
			})
			return
		}

		writeJSON(w, http.StatusOK, LoginResponse{
			Token:    token,
			Username: user.Username,
			Role:     user.Role,
		})
	})

	// 3. Protected route: user profile (requires any valid token)
	mux.HandleFunc("GET /api/profile", AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		claims := r.Context().Value(userContextKey).(*CustomClaims)
		writeJSON(w, http.StatusOK, APIResponse{
			Status:  "success",
			Message: "Успешный доступ к личному профилю",
			Data: map[string]string{
				"username":  claims.Username,
				"role":      claims.Role,
				"issued_at": claims.IssuedAt.Time.Format(time.RFC3339),
			},
		})
	}))

	// 4. Admin-only route: admin dashboard / resources (requires role 'admin')
	mux.HandleFunc("GET /api/admin/dashboard", AuthMiddleware(RequireRole(RoleAdmin, func(w http.ResponseWriter, r *http.Request) {
		claims := r.Context().Value(userContextKey).(*CustomClaims)
		writeJSON(w, http.StatusOK, APIResponse{
			Status:  "success",
			Message: "Добро пожаловать в панель администратора!",
			Data: map[string]interface{}{
				"admin_user": claims.Username,
				"server_metrics": map[string]string{
					"status":  "healthy",
					"memory":  "optimal",
					"secrets": "AES-256 encrypted",
				},
			},
		})
	})))

	return mux
}
