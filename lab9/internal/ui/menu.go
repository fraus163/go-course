package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"lab9/internal/client"
	"lab9/internal/model"
)

// MenuController coordinates interactive CLI actions.
type MenuController struct {
	client  *client.Client
	printer *Printer
	input   *InputReader
}

// NewMenuController constructs a menu controller.
func NewMenuController(c *client.Client, in io.Reader, out io.Writer) *MenuController {
	p := &Printer{out: out}
	ir := NewInputReader(in, out)
	return &MenuController{
		client:  c,
		printer: p,
		input:   ir,
	}
}

// Run starts the main interactive loop.
func (m *MenuController) Run() {

	for {
		m.printer.PrintSessionStatus(m.client.Session(), m.client.BaseURL())
		m.printMainMenu()

		choice := m.input.ReadString("Выберите действие", "")
		fmt.Println()

		switch choice {
		case "1":
			m.handleListUsers()
		case "2":
			m.handleGetUserByID()
		case "3":
			m.handleCreateUser()
		case "4":
			m.handleUpdateUser()
		case "5":
			m.handleDeleteUser()
		case "6":
			m.handleAuthMenu()
		case "7":
			m.handleHealthCheck()
		case "8":
			m.handleMultiClientDemo()
		case "0", "exit", "quit", "q":
			m.printer.PrintInfo("Завершение работы клиента. До свидания!")
			return
		default:
			m.printer.PrintWarning("Неизвестный пункт меню. Пожалуйста, введите число от 0 до 8.")
		}
		fmt.Println()
	}
}

func (m *MenuController) printMainMenu() {
	fmt.Print(colorBold + `  ГЛАВНОЕ МЕНЮ:
  1. Список пользователей (пагинация и фильтры)
  2. Найти пользователя по ID
  3. Добавить нового пользователя (Create)
  4. Обновить данные пользователя (Update)
  5. Удалить пользователя (Delete)
  6. Авторизация и управление сессией (Login / Logout / Токен)
  7. Проверить доступность сервера (Healthcheck)
  8. Многопоточная симуляция клиентов (Multi-client)
  0. Выход из программы
` + colorReset)
}

func (m *MenuController) handleListUsers() {
	fmt.Println(colorCyan + colorBold + "--- Список пользователей ---" + colorReset)
	page := m.input.ReadInt("Номер страницы (page)", 1, 1000, 1)
	limit := m.input.ReadInt("Количество на странице (limit)", 1, 100, 10)

	applyFilter := m.input.Confirm("Применить фильтры (по имени / возрасту)?")
	var filter model.UserFilter
	if applyFilter {
		if name := m.input.ReadOptionalString("Фильтр по имени (подстрока)"); name != nil {
			filter.Name = *name
		}
		if email := m.input.ReadOptionalString("Фильтр по email"); email != nil {
			filter.Email = *email
		}
		if minAge := m.input.ReadOptionalInt("Минимальный возраст", 0, 150); minAge != nil {
			filter.MinAge = minAge
		}
		if maxAge := m.input.ReadOptionalInt("Максимальный возраст", 0, 150); maxAge != nil {
			filter.MaxAge = maxAge
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := m.client.ListUsers(ctx, filter, model.Pagination{Page: page, Limit: limit})
	if err != nil {
		m.printer.PrintError(err)
		return
	}

	m.printer.PrintUsersTable(resp)
}

func (m *MenuController) handleGetUserByID() {
	fmt.Println(colorCyan + colorBold + "--- Поиск пользователя по ID ---" + colorReset)
	id := m.input.ReadInt("Введите ID пользователя", 1, 1000000000, 0)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := m.client.GetUser(ctx, int64(id))
	if err != nil {
		m.printer.PrintError(err)
		return
	}

	m.printer.PrintUser(user)
}

func (m *MenuController) handleCreateUser() {
	fmt.Println(colorCyan + colorBold + "--- Создание нового пользователя ---" + colorReset)
	name := m.input.ReadString("Имя пользователя", "")
	email := m.input.ReadString("Email адрес", "")
	age := m.input.ReadInt("Возраст (лет)", 1, 150, 25)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	created, err := m.client.CreateUser(ctx, model.CreateUserRequest{
		Name:  name,
		Email: email,
		Age:   age,
	})
	if err != nil {
		m.printer.PrintError(err)
		return
	}

	m.printer.PrintSuccess("Пользователь успешно создан! Назначен ID: %d", created.ID)
	m.printer.PrintUser(created)
}

func (m *MenuController) handleUpdateUser() {
	fmt.Println(colorCyan + colorBold + "--- Обновление данных пользователя ---" + colorReset)
	id := m.input.ReadInt("Введите ID пользователя для обновления", 1, 1000000000, 0)

	// Fetch current state first
	fetchCtx, fetchCancel := context.WithTimeout(context.Background(), 10*time.Second)
	currentUser, err := m.client.GetUser(fetchCtx, int64(id))
	fetchCancel()
	if err != nil {
		m.printer.PrintError(err)
		return
	}

	fmt.Println(colorDim + "Текущие данные пользователя:" + colorReset)
	m.printer.PrintUser(currentUser)

	fmt.Println(colorDim + "Введите новые данные (или Enter, чтобы оставить без изменений):" + colorReset)
	newName := m.input.ReadOptionalString("Новое имя")
	newEmail := m.input.ReadOptionalString("Новый email")
	newAge := m.input.ReadOptionalInt("Новый возраст", 1, 150)

	if newName == nil && newEmail == nil && newAge == nil {
		m.printer.PrintInfo("Ни одно поле не было изменено.")
		return
	}

	updateCtx, updateCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer updateCancel()

	updated, err := m.client.UpdateUser(updateCtx, int64(id), model.UpdateUserRequest{
		Name:  newName,
		Email: newEmail,
		Age:   newAge,
	})
	if err != nil {
		m.printer.PrintError(err)
		return
	}

	m.printer.PrintSuccess("Данные пользователя #%d успешно обновлены!", updated.ID)
	m.printer.PrintUser(updated)
}

func (m *MenuController) handleDeleteUser() {
	fmt.Println(colorCyan + colorBold + "--- Удаление пользователя ---" + colorReset)
	id := m.input.ReadInt("Введите ID пользователя для удаления", 1, 1000000000, 0)

	if !m.input.Confirm(fmt.Sprintf("Вы уверены, что хотите безвозвратно удалить пользователя #%d?", id)) {
		m.printer.PrintInfo("Операция удаления отменена пользователем.")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := m.client.DeleteUser(ctx, int64(id)); err != nil {
		m.printer.PrintError(err)
		return
	}

	m.printer.PrintSuccess("Пользователь #%d успешно удалён!", id)
}

func (m *MenuController) handleAuthMenu() {
	fmt.Println(colorCyan + colorBold + "--- Управление авторизацией и токеном сессии ---" + colorReset)
	fmt.Println("1. Войти под логином и паролем (POST /auth/login)")
	fmt.Println("2. Ввести существующий токен сессии вручную")
	fmt.Println("3. Выйти из системы (Logout, очистить токен)")
	fmt.Println("4. Показать подробную информацию о текущей сессии")
	fmt.Println("0. Назад в главное меню")

	subChoice := m.input.ReadString("Выберите действие", "0")
	switch subChoice {
	case "1":
		username := m.input.ReadString("Логин (username)", "admin")
		password := m.input.ReadString("Пароль (password)", "admin123")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		resp, err := m.client.Login(ctx, username, password)
		if err != nil {
			m.printer.PrintError(err)
			return
		}

		m.printer.PrintSuccess("Успешная авторизация! Пользователь: %s | Роль: %s", resp.Username, resp.Role)
		m.printer.PrintInfo("Сессионный токен сохранён и будет автоматически передаваться в заголовках.")

	case "2":
		token := m.input.ReadString("Вставьте строку токена", "")
		username := m.input.ReadString("Имя пользователя (для отображения)", "user")
		if err := m.client.SetToken(token, username); err != nil {
			m.printer.PrintError(err)
			return
		}
		m.printer.PrintSuccess("Токен успешно сохранён в файле сессии.")

	case "3":
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := m.client.Logout(ctx); err != nil {
			m.printer.PrintError(err)
			return
		}
		m.printer.PrintSuccess("Сессия завершена. Локальный токен удалён.")

	case "4":
		sess := m.client.Session()
		if sess == nil || sess.Token == "" {
			m.printer.PrintWarning("Текущая сессия отсутствует (вы не авторизованы).")
		} else {
			fmt.Printf("Пользователь : %s\n", sess.Username)
			fmt.Printf("Токен        : %s\n", sess.Token)
			fmt.Printf("Сервер       : %s\n", sess.ServerURL)
			fmt.Printf("Время входа  : %s\n", sess.LoggedAt.Format(time.RFC3339))
			fmt.Printf("Истекает     : %s\n", sess.ExpiresAt.Format(time.RFC3339))
		}
	}
}

func (m *MenuController) handleHealthCheck() {
	m.printer.PrintInfo("Проверка связи с сервером %s...", m.client.BaseURL())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data, err := m.client.Health(ctx)
	if err != nil {
		m.printer.PrintError(err)
		return
	}

	m.printer.PrintSuccess("Сервер доступен и отвечает нормально!")
	for k, v := range data {
		fmt.Printf("  • %s: %v\n", k, v)
	}
}

// handleMultiClientDemo demonstrates requirement 5:
// Multiple clients interacting concurrently with the server.
func (m *MenuController) handleMultiClientDemo() {
	fmt.Println(colorCyan + colorBold + "--- Симуляция одновременной работы нескольких клиентов ---" + colorReset)
	numClients := m.input.ReadInt("Количество параллельных клиентов", 2, 50, 5)
	requestsPerClient := m.input.ReadInt("Операций на каждого клиента", 1, 50, 4)

	m.printer.PrintInfo("Запуск %d независимых клиентов, каждый выполняет %d операций...", numClients, requestsPerClient)

	var wg sync.WaitGroup
	type clientResult struct {
		clientID   string
		successOps int
		failOps    int
		duration   time.Duration
	}

	results := make([]clientResult, numClients)
	start := time.Now()

	for i := 0; i < numClients; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			cid := fmt.Sprintf("worker-%02d", idx+1)

			// Create independent client instance with memory storage
			subClient, err := client.New(client.Config{
				BaseURL:      m.client.BaseURL(),
				Timeout:      10 * time.Second,
				SessionStore: client.NewMemorySessionStore(),
				ClientID:     cid,
			})
			if err != nil {
				results[idx] = clientResult{clientID: cid, failOps: requestsPerClient}
				return
			}

			// Login as unique user
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()

			username := fmt.Sprintf("agent_%d", idx+1)
			_, _ = subClient.Login(ctx, username, "agentpass")

			clientStart := time.Now()
			success := 0
			fail := 0
			var lastCreatedID int64

			for op := 0; op < requestsPerClient; op++ {
				opType := op % 4
				switch opType {
				case 0:
					// Create user
					u, err := subClient.CreateUser(ctx, model.CreateUserRequest{
						Name:  fmt.Sprintf("User from %s op %d", cid, op+1),
						Email: fmt.Sprintf("u_%s_%d_%d@test.com", cid, op+1, time.Now().UnixNano()%10000000),
						Age:   20 + op,
					})
					if err == nil && u != nil && u.ID > 0 {
						lastCreatedID = u.ID
						success++
					} else {
						fail++
					}
				case 1:
					// List users
					_, err := subClient.ListUsers(ctx, model.UserFilter{}, model.Pagination{Page: 1, Limit: 5})
					if err == nil {
						success++
					} else {
						fail++
					}
				case 2:
					// Health check
					_, err := subClient.Health(ctx)
					if err == nil {
						success++
					} else {
						fail++
					}
				case 3:
					// Get user
					targetID := lastCreatedID
					if targetID <= 0 {
						targetID = 1
					}
					_, err := subClient.GetUser(ctx, targetID)
					if err == nil || errors.Is(err, client.ErrNotFound) {
						success++
					} else {
						fail++
					}
				}
			}

			results[idx] = clientResult{
				clientID:   cid,
				successOps: success,
				failOps:    fail,
				duration:   time.Since(clientStart),
			}
		}()
	}

	wg.Wait()
	totalElapsed := time.Since(start)

	// Summary output
	fmt.Println()
	m.printer.PrintSuccess("Симуляция завершена за %v!", totalElapsed.Round(time.Millisecond))

	fmt.Println(colorBold + "+------------+------------------+-----------------+--------------+" + colorReset)
	fmt.Printf("| %-10s | %-16s | %-15s | %-12s |\n", "Клиент ID", "Успешных опер.", "Ошибок", "Время работы")
	fmt.Println(colorBold + "+------------+------------------+-----------------+--------------+" + colorReset)

	totalSuccess := 0
	totalFail := 0
	for _, res := range results {
		totalSuccess += res.successOps
		totalFail += res.failOps
		fmt.Printf("| %-10s | %-16d | %-15d | %-12s |\n",
			res.clientID, res.successOps, res.failOps, res.duration.Round(time.Millisecond))
	}
	fmt.Println(colorBold + "+------------+------------------+-----------------+--------------+" + colorReset)
	fmt.Printf("ИТОГО: %d успешных запросов, %d ошибок. Общее время: %v\n",
		totalSuccess, totalFail, totalElapsed.Round(time.Millisecond))
}
