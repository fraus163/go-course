package model

import (
	"fmt"
	"strings"
)

// APIError represents structured error responses returned by the server.
type APIError struct {
	Code    int               `json:"code"`
	ErrorMsg string           `json:"error"`
	Details map[string]string `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	if len(e.Details) == 0 {
		return fmt.Sprintf("API error (HTTP %d): %s", e.Code, e.ErrorMsg)
	}

	parts := make([]string, 0, len(e.Details))
	for k, v := range e.Details {
		parts = append(parts, fmt.Sprintf("%s: %s", k, v))
	}
	return fmt.Sprintf("API error (HTTP %d): %s [%s]", e.Code, e.ErrorMsg, strings.Join(parts, "; "))
}
