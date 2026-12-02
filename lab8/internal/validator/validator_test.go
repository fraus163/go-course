package validator_test

import (
	"strings"
	"testing"

	"lab8/internal/model"
	"lab8/internal/validator"
)

func TestValidateCreateUser(t *testing.T) {
	tests := []struct {
		name      string
		req       model.CreateUserRequest
		wantField string
		wantErr   bool
	}{
		{
			name: "Valid user",
			req: model.CreateUserRequest{
				Name:  "Alice Johnson",
				Email: "alice@example.com",
				Age:   25,
			},
			wantErr: false,
		},
		{
			name: "Empty name",
			req: model.CreateUserRequest{
				Name:  "   ",
				Email: "alice@example.com",
				Age:   25,
			},
			wantField: "name",
			wantErr:   true,
		},
		{
			name: "Too short name",
			req: model.CreateUserRequest{
				Name:  "A",
				Email: "alice@example.com",
				Age:   25,
			},
			wantField: "name",
			wantErr:   true,
		},
		{
			name: "Too long name",
			req: model.CreateUserRequest{
				Name:  strings.Repeat("a", 101),
				Email: "alice@example.com",
				Age:   25,
			},
			wantField: "name",
			wantErr:   true,
		},
		{
			name: "Invalid email",
			req: model.CreateUserRequest{
				Name:  "Bob",
				Email: "not-an-email",
				Age:   30,
			},
			wantField: "email",
			wantErr:   true,
		},
		{
			name: "Empty email",
			req: model.CreateUserRequest{
				Name:  "Bob",
				Email: "",
				Age:   30,
			},
			wantField: "email",
			wantErr:   true,
		},
		{
			name: "Negative age",
			req: model.CreateUserRequest{
				Name:  "Bob",
				Email: "bob@example.com",
				Age:   -5,
			},
			wantField: "age",
			wantErr:   true,
		},
		{
			name: "Age over 150",
			req: model.CreateUserRequest{
				Name:  "Bob",
				Email: "bob@example.com",
				Age:   151,
			},
			wantField: "age",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := validator.ValidateCreateUser(&tt.req)
			if tt.wantErr {
				if errs == nil || !errs.HasErrors() {
					t.Fatalf("expected error for %s, got nil", tt.wantField)
				}
				if _, ok := errs[tt.wantField]; !ok {
					t.Fatalf("expected error on field %q, got errors: %v", tt.wantField, errs)
				}
			} else {
				if errs != nil && errs.HasErrors() {
					t.Fatalf("unexpected validation errors: %v", errs)
				}
			}
		})
	}
}

func TestValidateUpdateUser(t *testing.T) {
	name := "Valid New Name"
	email := "valid@example.com"
	age := 30
	empty := ""
	invalidEmail := "bad-email"
	negAge := -1

	tests := []struct {
		name      string
		req       model.UpdateUserRequest
		wantField string
		wantErr   bool
	}{
		{
			name: "Valid update all fields",
			req: model.UpdateUserRequest{
				Name:  &name,
				Email: &email,
				Age:   &age,
			},
			wantErr: false,
		},
		{
			name:    "Empty payload (no fields provided)",
			req:     model.UpdateUserRequest{},
			wantField: "body",
			wantErr: true,
		},
		{
			name: "Empty name",
			req: model.UpdateUserRequest{
				Name: &empty,
			},
			wantField: "name",
			wantErr:   true,
		},
		{
			name: "Invalid email",
			req: model.UpdateUserRequest{
				Email: &invalidEmail,
			},
			wantField: "email",
			wantErr:   true,
		},
		{
			name: "Negative age",
			req: model.UpdateUserRequest{
				Age: &negAge,
			},
			wantField: "age",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := validator.ValidateUpdateUser(&tt.req)
			if tt.wantErr {
				if errs == nil || !errs.HasErrors() {
					t.Fatalf("expected error for %s, got nil", tt.wantField)
				}
				if _, ok := errs[tt.wantField]; !ok {
					t.Fatalf("expected error on field %q, got errors: %v", tt.wantField, errs)
				}
			} else {
				if errs != nil && errs.HasErrors() {
					t.Fatalf("unexpected errors: %v", errs)
				}
			}
		})
	}
}
