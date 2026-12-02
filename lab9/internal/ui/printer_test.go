package ui_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"lab9/internal/model"
	"lab9/internal/ui"
)

func TestPrinterUserAndTable(t *testing.T) {
	var buf bytes.Buffer
	p := ui.NewPrinter()
	p.SetWriter(&buf)

	u := &model.User{
		ID:        123,
		Name:      "Иван Тестов",
		Email:     "ivan@test.ru",
		Age:       33,
		CreatedAt: time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC),
	}

	p.PrintUser(u)
	output := buf.String()
	if !strings.Contains(output, "123") || !strings.Contains(output, "Иван Тестов") || !strings.Contains(output, "ivan@test.ru") {
		t.Errorf("PrintUser output missing expected user fields: %s", output)
	}

	buf.Reset()
	resp := &model.PaginatedResponse[model.User]{
		Data:       []model.User{*u},
		Total:      1,
		Page:       1,
		Limit:      10,
		TotalPages: 1,
	}

	p.PrintUsersTable(resp)
	tableOutput := buf.String()
	if !strings.Contains(tableOutput, "Иван Тестов") || !strings.Contains(tableOutput, "Всего пользователей: 1") {
		t.Errorf("PrintUsersTable output missing expected table content: %s", tableOutput)
	}
}

func TestPrinterError(t *testing.T) {
	var buf bytes.Buffer
	p := ui.NewPrinter()
	p.SetWriter(&buf)

	apiErr := &model.APIError{
		Code:     422,
		ErrorMsg: "Validation failed",
		Details: map[string]string{
			"email": "invalid email format",
		},
	}

	p.PrintError(apiErr)
	out := buf.String()
	if !strings.Contains(out, "422") || !strings.Contains(out, "Validation failed") || !strings.Contains(out, "invalid email format") {
		t.Errorf("PrintError output missing expected error details: %s", out)
	}
}
