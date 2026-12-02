package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"lab8/internal/service"
)

type ErrorResponse struct {
	Error   string            `json:"error"`
	Code    int               `json:"code"`
	Details map[string]string `json:"details,omitempty"`
}

// RespondJSON serializes payload as JSON with the given status code.
func RespondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload != nil {
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			log.Printf("ERROR: failed to encode JSON response: %v", err)
		}
	}
}

// RespondError writes a structured JSON error response.
func RespondError(w http.ResponseWriter, status int, message string, details map[string]string) {
	resp := ErrorResponse{
		Error:   message,
		Code:    status,
		Details: details,
	}
	RespondJSON(w, status, resp)
}

// HandleServiceError is a centralized error handler mapping domain/service errors to HTTP responses.
func HandleServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	var valErr *service.ServiceValidationError
	if errors.As(err, &valErr) {
		RespondError(w, http.StatusUnprocessableEntity, "Validation error", valErr.Errors)
		return
	}

	if errors.Is(err, service.ErrNotFound) {
		RespondError(w, http.StatusNotFound, "Resource not found", nil)
		return
	}

	if errors.Is(err, service.ErrEmailConflict) {
		RespondError(w, http.StatusConflict, "Email already exists", map[string]string{
			"email": "A user with this email address already exists",
		})
		return
	}

	if errors.Is(err, service.ErrInvalidID) {
		RespondError(w, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	log.Printf("ERROR: unhandled internal error: %v", err)
	RespondError(w, http.StatusInternalServerError, "Internal server error", nil)
}
