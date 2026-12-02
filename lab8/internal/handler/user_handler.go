package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"lab8/internal/model"
	"lab8/internal/service"
)

type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// RegisterRoutes mounts all user routes on the given ServeMux.
func (h *UserHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /users", h.GetUsers)
	mux.HandleFunc("GET /users/{id}", h.GetUserByID)
	mux.HandleFunc("POST /users", h.CreateUser)
	mux.HandleFunc("PUT /users/{id}", h.UpdateUser)
	mux.HandleFunc("DELETE /users/{id}", h.DeleteUser)
}

// GetUsers handles GET /users (with pagination and filtering)
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	pagination := model.Pagination{
		Page:  1,
		Limit: 10,
	}

	if pageStr := q.Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			pagination.Page = page
		} else {
			RespondError(w, http.StatusBadRequest, "Invalid 'page' parameter", map[string]string{
				"page": "must be a positive integer",
			})
			return
		}
	}

	if limitStr := q.Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			pagination.Limit = limit
		} else {
			RespondError(w, http.StatusBadRequest, "Invalid 'limit' parameter", map[string]string{
				"limit": "must be a positive integer",
			})
			return
		}
	}

	filter := model.UserFilter{
		Name:  strings.TrimSpace(q.Get("name")),
		Email: strings.TrimSpace(q.Get("email")),
	}

	if ageStr := q.Get("age"); ageStr != "" {
		if age, err := strconv.Atoi(ageStr); err == nil {
			filter.Age = &age
		} else {
			RespondError(w, http.StatusBadRequest, "Invalid 'age' query parameter", map[string]string{
				"age": "must be a valid integer",
			})
			return
		}
	}

	if minAgeStr := q.Get("min_age"); minAgeStr != "" {
		if minAge, err := strconv.Atoi(minAgeStr); err == nil {
			filter.MinAge = &minAge
		} else {
			RespondError(w, http.StatusBadRequest, "Invalid 'min_age' query parameter", map[string]string{
				"min_age": "must be a valid integer",
			})
			return
		}
	}

	if maxAgeStr := q.Get("max_age"); maxAgeStr != "" {
		if maxAge, err := strconv.Atoi(maxAgeStr); err == nil {
			filter.MaxAge = &maxAge
		} else {
			RespondError(w, http.StatusBadRequest, "Invalid 'max_age' query parameter", map[string]string{
				"max_age": "must be a valid integer",
			})
			return
		}
	}

	resp, err := h.svc.GetUsers(r.Context(), filter, pagination)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	RespondJSON(w, http.StatusOK, resp)
}

// GetUserByID handles GET /users/{id}
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid user ID in URL path", map[string]string{
			"id": "must be a positive integer",
		})
		return
	}

	user, err := h.svc.GetUserByID(r.Context(), id)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	RespondJSON(w, http.StatusOK, user)
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB limit

	var req model.CreateUserRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid JSON body", map[string]string{
			"body": err.Error(),
		})
		return
	}

	user, err := h.svc.CreateUser(r.Context(), req)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	RespondJSON(w, http.StatusCreated, user)
}

// UpdateUser handles PUT /users/{id}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid user ID in URL path", map[string]string{
			"id": "must be a positive integer",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1048576)

	var req model.UpdateUserRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid JSON body", map[string]string{
			"body": err.Error(),
		})
		return
	}

	user, err := h.svc.UpdateUser(r.Context(), id, req)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	RespondJSON(w, http.StatusOK, user)
}

// DeleteUser handles DELETE /users/{id}
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid user ID in URL path", map[string]string{
			"id": "must be a positive integer",
		})
		return
	}

	if err := h.svc.DeleteUser(r.Context(), id); err != nil {
		HandleServiceError(w, err)
		return
	}

	RespondJSON(w, http.StatusOK, map[string]string{
		"message": "User deleted successfully",
	})
}

func parseID(r *http.Request) (int64, error) {
	idStr := r.PathValue("id")
	if idStr == "" {
		// Fallback for custom routing or testing if PathValue is not populated
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) >= 2 && parts[0] == "users" {
			idStr = parts[1]
		}
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return 0, service.ErrInvalidID
	}
	return id, nil
}
