package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"
)

func runDemo() {
	fmt.Println("==================================================================")
	fmt.Println("    ДЕМОНСТРАЦИЯ ЗАЩИТЫ REST API С ПОМОЩЬЮ JWT И RBAC")
	fmt.Println("==================================================================")

	router := SetupRouter()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
		return
	}
	defer ln.Close()

	baseURL := "http://" + ln.Addr().String()
	go func() {
		_ = http.Serve(ln, router)
	}()

	time.Sleep(50 * time.Millisecond)

	client := &http.Client{Timeout: 3 * time.Second}

	// 1. Public route test
	fmt.Println("\n[ТЕСТ 1] Запрос к общедоступному ресурсу GET /api/public (без токена):")
	resp, err := client.Get(baseURL + "/api/public")
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s | Ответ: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 2. Protected route without token
	fmt.Println("\n[ТЕСТ 2] Запрос к защищённому ресурсу GET /api/profile БЕЗ токена:")
	resp, _ = client.Get(baseURL + "/api/profile")
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s (ОЖИДАЕМЫЙ ОТКАЗ) | Ответ: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 3. Protected route with corrupted token
	fmt.Println("\n[ТЕСТ 3] Запрос с НЕВАЛИДНЫМ / ПОДДЕЛЬНЫМ токеном:")
	badReq, _ := http.NewRequest(http.MethodGet, baseURL+"/api/profile", nil)
	badReq.Header.Set("Authorization", "Bearer bad.jwt.token")
	resp, _ = client.Do(badReq)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s (ОЖИДАЕМЫЙ ОТКАЗ) | Ответ: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 4. Login as standard user (bob)
	fmt.Println("\n[ТЕСТ 4] Аутентификация обычного пользователя 'bob' (роль: user):")
	loginData, _ := json.Marshal(LoginRequest{Username: "bob", Password: "password123"})
	resp, _ = client.Post(baseURL+"/api/login", "application/json", bytes.NewReader(loginData))
	var userLogin LoginResponse
	_ = json.NewDecoder(resp.Body).Decode(&userLogin)
	resp.Body.Close()
	fmt.Printf("  Статус: %d | Получен JWT: %s... (роль: %s)\n", resp.StatusCode, userLogin.Token[:30], userLogin.Role)

	// 5. User accesses /api/profile
	fmt.Println("\n[ТЕСТ 5] Пользователь 'bob' запрашивает GET /api/profile:")
	userReq, _ := http.NewRequest(http.MethodGet, baseURL+"/api/profile", nil)
	userReq.Header.Set("Authorization", "Bearer "+userLogin.Token)
	resp, _ = client.Do(userReq)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s | Ответ: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 6. User attempts admin route /api/admin/dashboard
	fmt.Println("\n[ТЕСТ 6] Пользователь 'bob' (роль 'user') пытается получить доступ к ресурсу администратора:")
	adminAttemptReq, _ := http.NewRequest(http.MethodGet, baseURL+"/api/admin/dashboard", nil)
	adminAttemptReq.Header.Set("Authorization", "Bearer "+userLogin.Token)
	resp, _ = client.Do(adminAttemptReq)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s (RBAC: ДОСТУП ЗАПРЕЩЁН) | Ответ: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 7. Login as admin (alice)
	fmt.Println("\n[ТЕСТ 7] Аутентификация администратора 'alice' (роль: admin):")
	adminLoginData, _ := json.Marshal(LoginRequest{Username: "alice", Password: "password123"})
	resp, _ = client.Post(baseURL+"/api/login", "application/json", bytes.NewReader(adminLoginData))
	var adminLogin LoginResponse
	_ = json.NewDecoder(resp.Body).Decode(&adminLogin)
	resp.Body.Close()
	fmt.Printf("  Статус: %d | Получен JWT администратора (роль: %s)\n", resp.StatusCode, adminLogin.Role)

	// 8. Admin accesses /api/admin/dashboard
	fmt.Println("\n[ТЕСТ 8] Администратор 'alice' запрашивает GET /api/admin/dashboard:")
	adminReq, _ := http.NewRequest(http.MethodGet, baseURL+"/api/admin/dashboard", nil)
	adminReq.Header.Set("Authorization", "Bearer "+adminLogin.Token)
	resp, _ = client.Do(adminReq)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s | Ответ: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	fmt.Println("\n==================================================================")
	fmt.Println("  ДЕМОНСТРАЦИЯ JWT И RBAC УСПЕШНО ЗАВЕРШЕНА!")
	fmt.Println("==================================================================")
}

func main() {
	serverFlag := flag.Bool("server", false, "Запустить HTTP REST API сервер")
	portFlag := flag.String("port", "8080", "Порт сервера")
	demoFlag := flag.Bool("demo", false, "Запустить демонстрацию тестов безопасности REST API")
	flag.Parse()

	if *serverFlag {
		addr := ":" + *portFlag
		fmt.Printf("Сервер REST API запущен на http://localhost%s\n", addr)
		fmt.Println("Доступные эндпоинты:")
		fmt.Println("  POST /api/login          - получение JWT токена (alice/password123, bob/password123)")
		fmt.Println("  GET  /api/public         - публичный эндпоинт")
		fmt.Println("  GET  /api/profile        - профиль пользователя (требует JWT)")
		fmt.Println("  GET  /api/admin/dashboard - панель администратора (требует роль admin)")
		if err := http.ListenAndServe(addr, SetupRouter()); err != nil {
			fmt.Printf("Ошибка сервера: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Default to demo if not running server
	_ = demoFlag
	runDemo()
}
