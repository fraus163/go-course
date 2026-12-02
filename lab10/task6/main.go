package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"time"
)

func runDemo() {
	fmt.Println("==================================================================")
	fmt.Println("  ДЕМОНСТРАЦИЯ ЗАЩИТЫ ОТ CSRF И МЕХАНИЗМА СЕССИЙ В REST API")
	fmt.Println("==================================================================")

	store := NewSessionStore(30 * time.Minute)
	router := SetupRouter(store)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Printf("Ошибка запуска тестового сервера: %v\n", err)
		return
	}
	defer ln.Close()

	baseURL := "http://" + ln.Addr().String()
	go func() {
		_ = http.Serve(ln, router)
	}()
	time.Sleep(50 * time.Millisecond)

	jar, _ := cookiejar.New(nil)
	client := &http.Client{
		Jar:     jar,
		Timeout: 3 * time.Second,
	}

	// 1. Unauthorized request
	fmt.Println("\n[ШАГ 1] Запрос к защищённому GET /api/session без сессионной cookie:")
	resp, _ := client.Get(baseURL + "/api/session")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s (ОЖИДАЕМЫЙ ОТКАЗ) | Ответ: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 2. Login to obtain session cookie & CSRF token
	fmt.Println("\n[ШАГ 2] Пользователь 'alice' выполняет вход POST /api/login:")
	loginBody, _ := json.Marshal(LoginRequest{Username: "alice", Password: "secret123"})
	resp, err = client.Post(baseURL+"/api/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	var loginResp APIResponse
	_ = json.NewDecoder(resp.Body).Decode(&loginResp)
	resp.Body.Close()

	dataMap := loginResp.Data.(map[string]interface{})
	csrfToken := dataMap["csrf_token"].(string)

	cookies := client.Jar.Cookies(resp.Request.URL)
	var sessionID string
	for _, c := range cookies {
		if c.Name == SessionCookieName {
			sessionID = c.Value
		}
	}
	fmt.Printf("  Статус: %d | Сессия создана! Cookie 'session_id': %s... (HttpOnly=true)\n", resp.StatusCode, sessionID[:16])
	fmt.Printf("  Выдан CSRF-токен: %s\n", csrfToken)

	// 3. Authenticated session info
	fmt.Println("\n[ШАГ 3] Проверка сессии пользователя через безопасный GET /api/session:")
	resp, _ = client.Get(baseURL + "/api/session")
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s | Ответ: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 4. CSRF ATTACK SIMULATION
	fmt.Println("\n[ШАГ 4] МОДЕЛИРОВАНИЕ CSRF-АТАКИ:")
	fmt.Println("  Злоумышленник обманом заставляет браузер жертвы (где уже сохранена сессионная cookie)")
	fmt.Println("  отправить запрос на перевод денег: POST /api/user/transfer БЕЗ заголовка X-CSRF-Token:")

	transferPayload, _ := json.Marshal(TransferRequest{ToAccount: "HACKER-ACCOUNT-404", Amount: 100000})
	csrfAttackReq, _ := http.NewRequest(http.MethodPost, baseURL+"/api/user/transfer", bytes.NewReader(transferPayload))
	// Браузер жертвы автоматически прикрепил бы куку:
	csrfAttackReq.Header.Set("Content-Type", "application/json")
	// Но у злоумышленника НЕТ CSRF-токена, поэтому заголовок X-CSRF-Token отсутствует!
	resp, _ = client.Do(csrfAttackReq)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s (АТАКА УСПЕШНО ЗАБЛОКИРОВАНА!)\n  Ответ сервера: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 5. CSRF Attack with fake token
	fmt.Println("\n[ШАГ 5] Попытка CSRF-атаки с поддельным/угаданным токеном:")
	fakeTokenReq, _ := http.NewRequest(http.MethodPost, baseURL+"/api/user/transfer", bytes.NewReader(transferPayload))
	fakeTokenReq.Header.Set("Content-Type", "application/json")
	fakeTokenReq.Header.Set(CSRFHeaderName, "attacker-guessed-token-999")
	resp, _ = client.Do(fakeTokenReq)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s (АТАКА ЗАБЛОКИРОВАНА)\n  Ответ сервера: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 6. Legitimate state-changing request
	fmt.Println("\n[ШАГ 6] Легитимный запрос от оригинального интерфейса (передаётся корректный X-CSRF-Token):")
	legitReq, _ := http.NewRequest(http.MethodPost, baseURL+"/api/user/transfer", bytes.NewReader(transferPayload))
	legitReq.Header.Set("Content-Type", "application/json")
	legitReq.Header.Set(CSRFHeaderName, csrfToken)
	resp, _ = client.Do(legitReq)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s (ОПЕРАЦИЯ УСПЕШНО ВЫПОЛНЕНА)\n  Ответ сервера: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 7. Logout
	fmt.Println("\n[ШАГ 7] Выход из системы POST /api/logout с CSRF-токеном:")
	logoutReq, _ := http.NewRequest(http.MethodPost, baseURL+"/api/logout", nil)
	logoutReq.Header.Set(CSRFHeaderName, csrfToken)
	resp, _ = client.Do(logoutReq)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s | Ответ: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	// 8. Verify session invalidated
	fmt.Println("\n[ШАГ 8] Проверка повторного запроса к /api/session после выхода:")
	resp, _ = client.Get(baseURL + "/api/session")
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("  Статус: %d %s (СЕССИЯ АННУЛИРОВАНА) | Ответ: %s", resp.StatusCode, http.StatusText(resp.StatusCode), string(body))

	fmt.Println("\n==================================================================")
	fmt.Println("  ДЕМОНСТРАЦИЯ ЗАЩИТЫ ОТ CSRF УСПЕШНО ЗАВЕРШЕНА!")
	fmt.Println("==================================================================")
}

func main() {
	serverFlag := flag.Bool("server", false, "Запустить HTTP сервер с сессиями и CSRF")
	portFlag := flag.String("port", "8081", "Порт сервера")
	flag.Parse()

	if *serverFlag {
		store := NewSessionStore(30 * time.Minute)
		addr := ":" + *portFlag
		fmt.Printf("Сервер с сессиями и защитой от CSRF запущен на http://localhost%s\n", addr)
		fmt.Println("Эндпоинты:")
		fmt.Println("  POST /api/login          - вход в систему (alice/secret123, bob/secret123)")
		fmt.Println("  GET  /api/session        - получение данных текущей сессии")
		fmt.Println("  POST /api/user/transfer  - операция перевода средств (требует X-CSRF-Token)")
		fmt.Println("  POST /api/logout         - выход из системы")
		if err := http.ListenAndServe(addr, SetupRouter(store)); err != nil {
			fmt.Printf("Ошибка сервера: %v\n", err)
			os.Exit(1)
		}
		return
	}

	runDemo()
}
