package ui

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"lab9/internal/model"
)

// ANSI color escape sequences
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
)

// Printer formats and prints data to the console.
type Printer struct {
	out io.Writer
}

// NewPrinter creates a printer writing to os.Stdout.
func NewPrinter() *Printer {
	return &Printer{out: os.Stdout}
}

// SetWriter overrides output writer (useful for tests).
func (p *Printer) SetWriter(w io.Writer) {
	p.out = w
}

// PrintSuccess displays a success message.
func (p *Printer) PrintSuccess(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	fmt.Fprintf(p.out, "%s[УСПЕХ] %s%s\n", colorGreen+colorBold, msg, colorReset)
}

// PrintInfo displays an informational note.
func (p *Printer) PrintInfo(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	fmt.Fprintf(p.out, "%s[ИНФО] %s%s\n", colorCyan, msg, colorReset)
}

// PrintWarning displays a warning message.
func (p *Printer) PrintWarning(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	fmt.Fprintf(p.out, "%s[ВНИМАНИЕ] %s%s\n", colorYellow+colorBold, msg, colorReset)
}

// PrintError formats and displays errors, including field-level validation details.
func (p *Printer) PrintError(err error) {
	if err == nil {
		return
	}

	fmt.Fprintf(p.out, "%s[ОШИБКА] ", colorRed+colorBold)

	var apiErr *model.APIError
	if ok := isAPIError(err, &apiErr); ok {
		fmt.Fprintf(p.out, "Сервер вернул статус %d: %s%s\n", apiErr.Code, apiErr.ErrorMsg, colorReset)
		if len(apiErr.Details) > 0 {
			fmt.Fprintln(p.out, colorYellow+"  Детали ошибок валидации:")
			keys := make([]string, 0, len(apiErr.Details))
			for k := range apiErr.Details {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Fprintf(p.out, "    • %s: %s\n", k, apiErr.Details[k])
			}
			fmt.Print(colorReset)
		}
		return
	}

	fmt.Fprintf(p.out, "%v%s\n", err, colorReset)
}

func isAPIError(err error, target **model.APIError) bool {
	if e, ok := err.(*model.APIError); ok {
		*target = e
		return true
	}
	return false
}

// PrintUser displays a single user in a detailed card layout.
func (p *Printer) PrintUser(u *model.User) {
	if u == nil {
		p.PrintWarning("Пользователь не найден")
		return
	}

	createdStr := u.CreatedAt.Format("02.01.2006 15:04:05")
	updatedStr := u.UpdatedAt.Format("02.01.2006 15:04:05")

	fmt.Fprintln(p.out, colorBold+"┌─── Информация о пользователе ──────────────────────────┐"+colorReset)
	fmt.Fprintf(p.out, "│ %-16s : %s%d%s\n", "ID", colorCyan+colorBold, u.ID, colorReset)
	fmt.Fprintf(p.out, "│ %-16s : %s%s%s\n", "Имя", colorBold, u.Name, colorReset)
	fmt.Fprintf(p.out, "│ %-16s : %s\n", "Email", u.Email)
	fmt.Fprintf(p.out, "│ %-16s : %d\n", "Возраст", u.Age)
	fmt.Fprintf(p.out, "│ %-16s : %s\n", "Создан", createdStr)
	fmt.Fprintf(p.out, "│ %-16s : %s\n", "Обновлён", updatedStr)
	fmt.Fprintln(p.out, colorBold+"└────────────────────────────────────────────────────────┘"+colorReset)
}

// PrintUsersTable displays a paginated list of users in a formatted table.
func (p *Printer) PrintUsersTable(resp *model.PaginatedResponse[model.User]) {
	if resp == nil || len(resp.Data) == 0 {
		fmt.Fprintln(p.out, colorYellow+"(список пользователей пуст)"+colorReset)
		return
	}

	// Columns widths
	const (
		wID    = 6
		wName  = 26
		wEmail = 30
		wAge   = 7
		wDate  = 20
	)

	sep := fmt.Sprintf("+%s+%s+%s+%s+%s+",
		strings.Repeat("-", wID),
		strings.Repeat("-", wName),
		strings.Repeat("-", wEmail),
		strings.Repeat("-", wAge),
		strings.Repeat("-", wDate),
	)

	fmt.Fprintln(p.out, sep)
	fmt.Fprintf(p.out, "| %-*s | %-*s | %-*s | %-*s | %-*s |\n",
		wID-2, "ID",
		wName-2, "ИМЯ",
		wEmail-2, "EMAIL",
		wAge-2, "ВОЗРАСТ",
		wDate-2, "ДАТА СОЗДАНИЯ",
	)
	fmt.Fprintln(p.out, sep)

	for _, u := range resp.Data {
		name := truncate(u.Name, wName-2)
		email := truncate(u.Email, wEmail-2)
		dateStr := u.CreatedAt.Format("02.01.2006 15:04")
		if u.CreatedAt.IsZero() {
			dateStr = "-"
		}

		fmt.Fprintf(p.out, "| %-*d | %-*s | %-*s | %-*d | %-*s |\n",
			wID-2, u.ID,
			wName-2, name,
			wEmail-2, email,
			wAge-2, u.Age,
			wDate-2, dateStr,
		)
	}
	fmt.Fprintln(p.out, sep)

	// Summary stats
	fmt.Fprintf(p.out, "%sВсего пользователей: %d | Страница %d из %d (лимит: %d)%s\n",
		colorDim, resp.Total, resp.Page, resp.TotalPages, resp.Limit, colorReset)
}

// PrintSessionStatus displays the current authorization status and token details.
func (p *Printer) PrintSessionStatus(sess *model.SessionInfo, serverURL string) {
	fmt.Fprintln(p.out, colorDim+"------------------------------------------------------------"+colorReset)
	fmt.Fprintf(p.out, " Сервер: %s%s%s\n", colorCyan, serverURL, colorReset)
	if sess != nil && sess.Token != "" {
		tokenPreview := sess.Token
		if len(tokenPreview) > 16 {
			tokenPreview = tokenPreview[:8] + "..." + tokenPreview[len(tokenPreview)-6:]
		}
		expStr := "бессрочно"
		if !sess.ExpiresAt.IsZero() {
			expStr = sess.ExpiresAt.Format("02.01.2006 15:04:05")
		}
		fmt.Fprintf(p.out, " Статус: %s[АВТОРИЗОВАН]%s Пользователь: %s%s%s | Токен: %s%s%s (истекает: %s)\n",
			colorGreen+colorBold, colorReset,
			colorBold, sess.Username, colorReset,
			colorPurple, tokenPreview, colorReset,
			expStr,
		)
	} else {
		fmt.Fprintf(p.out, " Статус: %s[НЕ АВТОРИЗОВАН]%s (запросы могут быть отклонены сервером)\n",
			colorYellow, colorReset)
	}
	fmt.Fprintln(p.out, colorDim+"------------------------------------------------------------"+colorReset)
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) > maxLen {
		if maxLen > 3 {
			return string(runes[:maxLen-3]) + "..."
		}
		return string(runes[:maxLen])
	}
	return s
}
