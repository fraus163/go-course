package validator

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"

	"lab8/internal/model"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// ValidationErrors stores validation error messages per field.
type ValidationErrors map[string]string

func (v ValidationErrors) Error() string {
	var msgs []string
	for field, msg := range v {
		msgs = append(msgs, fmt.Sprintf("%s: %s", field, msg))
	}
	return strings.Join(msgs, "; ")
}

// HasErrors returns true if any errors were accumulated.
func (v ValidationErrors) HasErrors() bool {
	return len(v) > 0
}

// Add appends a new error for the given field.
func (v ValidationErrors) Add(field, message string) {
	if _, exists := v[field]; !exists {
		v[field] = message
	}
}

// ValidateCreateUser checks the input payload for creating a user.
func ValidateCreateUser(req *model.CreateUserRequest) ValidationErrors {
	errs := make(ValidationErrors)

	name := strings.TrimSpace(req.Name)
	if name == "" {
		errs.Add("name", "Name is required")
	} else if len(name) < 2 {
		errs.Add("name", "Name must be at least 2 characters long")
	} else if len(name) > 100 {
		errs.Add("name", "Name cannot exceed 100 characters")
	}

	email := strings.TrimSpace(req.Email)
	if email == "" {
		errs.Add("email", "Email is required")
	} else if !isValidEmail(email) {
		errs.Add("email", "Email is not in a valid format")
	}

	if req.Age < 0 {
		errs.Add("age", "Age cannot be negative")
	} else if req.Age > 150 {
		errs.Add("age", "Age cannot exceed 150")
	}

	if errs.HasErrors() {
		return errs
	}
	return nil
}

// ValidateUpdateUser checks the input payload for updating a user.
func ValidateUpdateUser(req *model.UpdateUserRequest) ValidationErrors {
	errs := make(ValidationErrors)

	if req.Name == nil && req.Email == nil && req.Age == nil {
		errs.Add("body", "At least one field (name, email, age) must be provided for update")
		return errs
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			errs.Add("name", "Name cannot be empty")
		} else if len(name) < 2 {
			errs.Add("name", "Name must be at least 2 characters long")
		} else if len(name) > 100 {
			errs.Add("name", "Name cannot exceed 100 characters")
		}
	}

	if req.Email != nil {
		email := strings.TrimSpace(*req.Email)
		if email == "" {
			errs.Add("email", "Email cannot be empty")
		} else if !isValidEmail(email) {
			errs.Add("email", "Email is not in a valid format")
		}
	}

	if req.Age != nil {
		if *req.Age < 0 {
			errs.Add("age", "Age cannot be negative")
		} else if *req.Age > 150 {
			errs.Add("age", "Age cannot exceed 150")
		}
	}

	if errs.HasErrors() {
		return errs
	}
	return nil
}

// ValidateFilter validates user filtering parameters.
func ValidateFilter(filter *model.UserFilter) ValidationErrors {
	errs := make(ValidationErrors)

	if filter.Age != nil && (*filter.Age < 0 || *filter.Age > 150) {
		errs.Add("age", "Age must be between 0 and 150")
	}

	if filter.MinAge != nil && (*filter.MinAge < 0 || *filter.MinAge > 150) {
		errs.Add("min_age", "Min age must be between 0 and 150")
	}

	if filter.MaxAge != nil && (*filter.MaxAge < 0 || *filter.MaxAge > 150) {
		errs.Add("max_age", "Max age must be between 0 and 150")
	}

	if filter.MinAge != nil && filter.MaxAge != nil && *filter.MinAge > *filter.MaxAge {
		errs.Add("min_age", "Min age cannot be greater than max age")
	}

	if errs.HasErrors() {
		return errs
	}
	return nil
}

func isValidEmail(email string) bool {
	if _, err := mail.ParseAddress(email); err != nil {
		return false
	}
	return emailRegex.MatchString(email)
}
