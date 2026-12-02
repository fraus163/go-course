package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type contextKey string

const (
	sessionContextKey contextKey = "currentSession"
	SessionCookieName            = "session_id"
	CSRFHeaderName               = "X-CSRF-Token"
)

// Demo users database
var validUsers = map[string]string{
	"alice": "secret123",
	"bob":   "secret123",
}

type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TransferRequest struct {
	ToAccount string  `json:"to_account"`
	Amount    float64 `json:"amount"`
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(data)
}

// SessionMiddleware extracts session from cookie and validates it
func SessionMiddleware(store *SessionStore, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" {
			writeJSON(w, http.StatusUnauthorized, APIResponse{
				Status:  "error",
				Message: "Требуется авторизация: сессионная cookie отсутствует",
			})
			return
		}

		sess, ok := store.GetSession(cookie.Value)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, APIResponse{
				Status:  "error",
				Message: "Сессия недействительна или истекла. Пожалуйста, выполните вход.",
			})
			return
		}

		ctx := context.WithValue(r.Context(), sessionContextKey, sess)
		next(w, r.WithContext(ctx))
	}
}

// CSRFProtectionMiddleware ensures state-changing requests include a valid CSRF token
func CSRFProtectionMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Safe methods do not require CSRF token
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next(w, r)
			return
		}

		sess, ok := r.Context().Value(sessionContextKey).(*Session)
		if !ok || sess == nil {
			writeJSON(w, http.StatusUnauthorized, APIResponse{
				Status:  "error",
				Message: "Отсутствует активная сессия для проверки CSRF",
			})
			return
		}

		// Read token from header or URL query
		clientCSRF := r.Header.Get(CSRFHeaderName)
		if clientCSRF == "" {
			clientCSRF = r.URL.Query().Get("csrf_token")
		}

		if !ValidateCSRF(sess, clientCSRF) {
			writeJSON(w, http.StatusForbidden, APIResponse{
				Status:  "forbidden",
				Message: "CSRF-атака предотвращена: отсутствует или не совпадает токен " + CSRFHeaderName,
			})
			return
		}

		next(w, r)
	}
}

// SetupRouter initializes the REST API routes with session & CSRF protection
func SetupRouter(store *SessionStore) http.Handler {
	mux := http.NewServeMux()

	// 1. POST /api/login: sets session cookie and returns CSRF token
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, APIResponse{
				Status:  "error",
				Message: "Некорректный JSON",
			})
			return
		}

		expectedPass, ok := validUsers[req.Username]
		if !ok || expectedPass != req.Password {
			writeJSON(w, http.StatusUnauthorized, APIResponse{
				Status:  "error",
				Message: "Неверный логин или пароль",
			})
			return
		}

		sess, err := store.CreateSession(req.Username)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, APIResponse{
				Status:  "error",
				Message: "Ошибка создания сессии",
			})
			return
		}

		// Set HttpOnly cookie
		http.SetCookie(w, &http.Cookie{
			Name:     SessionCookieName,
			Value:    sess.ID,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Expires:  sess.ExpiresAt,
		})

		writeJSON(w, http.StatusOK, APIResponse{
			Status:  "success",
			Message: "Успешный вход в систему",
			Data: map[string]interface{}{
				"username":   sess.Username,
				"csrf_token": sess.CSRFToken,
				"expires_at": sess.ExpiresAt.Format(time.RFC3339),
			},
		})
	})

	// 2. GET /api/session: returns current session info (requires active session)
	mux.HandleFunc("GET /api/session", SessionMiddleware(store, func(w http.ResponseWriter, r *http.Request) {
		sess := r.Context().Value(sessionContextKey).(*Session)
		writeJSON(w, http.StatusOK, APIResponse{
			Status:  "success",
			Message: "Данные текущей сессии",
			Data: map[string]interface{}{
				"username":   sess.Username,
				"csrf_token": sess.CSRFToken,
				"created_at": sess.CreatedAt.Format(time.RFC3339),
			},
		})
	}))

	// 3. POST /api/user/transfer: State-changing operation (Requires Session + CSRF Protection)
	mux.HandleFunc("POST /api/user/transfer", SessionMiddleware(store, CSRFProtectionMiddleware(func(w http.ResponseWriter, r *http.Request) {
		sess := r.Context().Value(sessionContextKey).(*Session)

		var req TransferRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, APIResponse{
				Status:  "error",
				Message: "Некорректный JSON перевода",
			})
			return
		}

		if req.Amount <= 0 || strings.TrimSpace(req.ToAccount) == "" {
			writeJSON(w, http.StatusBadRequest, APIResponse{
				Status:  "error",
				Message: "Некорректная сумма или получатель",
			})
			return
		}

		writeJSON(w, http.StatusOK, APIResponse{
			Status:  "success",
			Message: "Перевод успешно выполнен!",
			Data: map[string]interface{}{
				"from_user":  sess.Username,
				"to_account": req.ToAccount,
				"amount":     req.Amount,
			},
		})
	})))

	// 4. POST /api/logout: destroys session and deletes cookie
	mux.HandleFunc("POST /api/logout", SessionMiddleware(store, CSRFProtectionMiddleware(func(w http.ResponseWriter, r *http.Request) {
		sess := r.Context().Value(sessionContextKey).(*Session)
		store.DeleteSession(sess.ID)

		// Clear cookie
		http.SetCookie(w, &http.Cookie{
			Name:     SessionCookieName,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			MaxAge:   -1,
		})

		writeJSON(w, http.StatusOK, APIResponse{
			Status:  "success",
			Message: "Вы успешно вышли из системы",
		})
	})))

	return mux
}
