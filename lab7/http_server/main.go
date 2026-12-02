package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Middleware логирования метода, URL и времени выполнения
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		duration := time.Since(start)
		log.Printf("[%s] %s %s - Время выполнения: %v", r.RemoteAddr, r.Method, r.URL.Path, duration)
	})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Привет! Это ответ сервера.\n"))
}

func dataHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Ошибка чтения тела запроса", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Проверяем валидность JSON
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "Некорректный формат JSON", http.StatusBadRequest)
		return
	}

	// Выводим полученный JSON в консоль сервера
	fmt.Printf("\n[HTTP POST /data] Получен JSON: %s\n\n", string(body))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"success","message":"Данные успешно приняты"}` + "\n"))
}

func main() {
	mux := http.NewServeMux()

	// Регистрация маршрутов
	mux.HandleFunc("GET /hello", helloHandler)
	mux.HandleFunc("POST /data", dataHandler)

	wrappedMux := loggingMiddleware(mux)

	server := &http.Server{
		Addr:         ":8081",
		Handler:      wrappedMux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("HTTP-сервер запущен на http://localhost:8081")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Ошибка HTTP-сервера: %v", err)
	}
}
