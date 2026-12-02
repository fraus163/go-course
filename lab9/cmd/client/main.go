package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"lab9/internal/client"
	"lab9/internal/ui"
)

func main() {
	serverURL := flag.String("url", "http://localhost:8080", "Base URL of the server API")
	sessionFile := flag.String("session", ".session.json", "Path to session persistence file")
	clientID := flag.String("id", "", "Custom client identifier")
	timeoutSec := flag.Int("timeout", 10, "HTTP request timeout in seconds")
	flag.Parse()

	// Check environment variable override
	if envURL := os.Getenv("SERVER_URL"); envURL != "" {
		*serverURL = envURL
	}

	sessionStore := client.NewFileSessionStore(*sessionFile)

	apiClient, err := client.New(client.Config{
		BaseURL:      *serverURL,
		Timeout:      time.Duration(*timeoutSec) * time.Second,
		SessionStore: sessionStore,
		ClientID:     *clientID,
	})
	if err != nil {
		log.Fatalf("Ошибка инициализации клиента: %v", err)
	}

	fmt.Printf("Инициализирован клиент с ID [%s], целевой сервер: %s\n", apiClient.ClientID(), apiClient.BaseURL())

	controller := ui.NewMenuController(apiClient, os.Stdin, os.Stdout)
	controller.Run()
}
