package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"lab8/internal/config"
	"lab8/internal/handler"
	"lab8/internal/middleware"
	"lab8/internal/repository"
	"lab8/internal/service"
)

func main() {
	cfg := config.Load()

	log.Printf("Starting User Management REST API...")
	log.Printf("Connecting to database [%s] at: %s", cfg.DBDriver, cfg.DBDSN)

	repo, err := repository.NewSQLRepository(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer func() {
		if err := repo.Close(); err != nil {
			log.Printf("Error closing database connection: %v", err)
		}
	}()

	svc := service.NewUserService(repo)
	userHandler := handler.NewUserHandler(svc)

	mux := http.NewServeMux()
	userHandler.RegisterRoutes(mux)
	authHandler := handler.NewAuthHandler()
	authHandler.RegisterRoutes(mux)

	// Health check route
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		handler.RespondJSON(w, http.StatusOK, map[string]string{
			"status": "UP",
			"driver": cfg.DBDriver,
		})
	})

	// Wrap mux with middleware chain
	var router http.Handler = mux
	router = middleware.CORS(router)
	router = middleware.Logger(router)
	router = middleware.Recovery(router)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Server run context for graceful shutdown
	serverCtx, serverStopCtx := context.WithCancel(context.Background())

	// Listen for syscall signals for process to interrupt/quit
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	go func() {
		<-sig

		// Shutdown signal with grace period of 10 seconds
		shutdownCtx, cancel := context.WithTimeout(serverCtx, 10*time.Second)
		defer cancel()

		go func() {
			<-shutdownCtx.Done()
			if errors.Is(shutdownCtx.Err(), context.DeadlineExceeded) {
				log.Fatal("Graceful shutdown timed out.. forcing exit.")
			}
		}()

		log.Println("Shutting down HTTP server...")
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
		serverStopCtx()
	}()

	fmt.Println("==================================================")
	fmt.Printf(" Server successfully listening on http://localhost:%s\n", cfg.Port)
	fmt.Printf(" Database: %s (%s)\n", cfg.DBDriver, cfg.DBDSN)
	fmt.Println(" Routes:")
	fmt.Println("   GET    /users         - List users (with pagination & filtering)")
	fmt.Println("   GET    /users/{id}    - Get user by ID")
	fmt.Println("   POST   /users         - Create new user")
	fmt.Println("   PUT    /users/{id}    - Update user")
	fmt.Println("   DELETE /users/{id}    - Delete user")
	fmt.Println("   GET    /health        - Healthcheck")
	fmt.Println("==================================================")

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("HTTP server ListenAndServe error: %v", err)
	}

	<-serverCtx.Done()
	log.Println("Server gracefully stopped.")
}
