package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"lab9/internal/client"
	"lab9/internal/model"
)

func main() {
	serverURL := flag.String("url", "http://localhost:8080", "Base URL of the server API")
	numClients := flag.Int("clients", 10, "Number of concurrent clients")
	opsPerClient := flag.Int("ops", 5, "Operations per client")
	flag.Parse()

	if envURL := os.Getenv("SERVER_URL"); envURL != "" {
		*serverURL = envURL
	}

	fmt.Printf("=== ТЕСТИРОВАНИЕ ОДНОВРЕМЕННОЙ РАБОТЫ МНОЖЕСТВА КЛИЕНТОВ ===\n")
	fmt.Printf("Целевой сервер : %s\n", *serverURL)
	fmt.Printf("Кол-во клиентов: %d\n", *numClients)
	fmt.Printf("Опер. на клиента: %d\n", *opsPerClient)
	fmt.Printf("Всего операций : %d\n\n", *numClients**opsPerClient)

	var wg sync.WaitGroup
	var totalSuccess int64
	var totalFailed int64

	startTime := time.Now()

	for i := 1; i <= *numClients; i++ {
		wg.Add(1)
		clientID := fmt.Sprintf("sim-client-%02d", i)

		go func(cid string, idx int) {
			defer wg.Done()

			c, err := client.New(client.Config{
				BaseURL:      *serverURL,
				Timeout:      15 * time.Second,
				SessionStore: client.NewMemorySessionStore(),
				ClientID:     cid,
			})
			if err != nil {
				log.Printf("[%s] Ошибка создания: %v", cid, err)
				atomic.AddInt64(&totalFailed, int64(*opsPerClient))
				return
			}

			// Login / acquire session token
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			username := fmt.Sprintf("user_%s", cid)
			_, _ = c.Login(ctx, username, "pass123")
			cancel()

			var lastCreatedID int64

			for op := 1; op <= *opsPerClient; op++ {
				opCtx, opCancel := context.WithTimeout(context.Background(), 5*time.Second)
				var opErr error

				// Alternate between operations: Create, List, Get, Health
				switch op % 4 {
				case 1:
					email := fmt.Sprintf("%s_%d_%d@multi.org", cid, op, time.Now().UnixNano()%10000000)
					u, err := c.CreateUser(opCtx, model.CreateUserRequest{
						Name:  fmt.Sprintf("User %s-%d", cid, op),
						Email: email,
						Age:   20 + rand.Intn(40),
					})
					if err == nil && u != nil {
						lastCreatedID = u.ID
					}
					opErr = err

				case 2:
					_, opErr = c.ListUsers(opCtx, model.UserFilter{}, model.Pagination{Page: 1, Limit: 5})

				case 3:
					targetID := lastCreatedID
					if targetID <= 0 {
						targetID = 1
					}
					_, opErr = c.GetUser(opCtx, targetID)
					if errors.Is(opErr, client.ErrNotFound) {
						// 404 is a valid HTTP conversation if ID doesn't exist
						opErr = nil
					}

				case 0:
					_, opErr = c.Health(opCtx)
				}
				opCancel()

				if opErr != nil {
					atomic.AddInt64(&totalFailed, 1)
					fmt.Printf("✖ [%s] Операция #%d не удалась: %v\n", cid, op, opErr)
				} else {
					atomic.AddInt64(&totalSuccess, 1)
					fmt.Printf("✔ [%s] Операция #%d успешно выполнена\n", cid, op)
				}
				time.Sleep(time.Duration(10+rand.Intn(20)) * time.Millisecond)
			}
		}(clientID, i)
	}

	wg.Wait()
	duration := time.Since(startTime)

	fmt.Println("\n================ РЕЗУЛЬТАТЫ СИМУЛЯЦИИ ================")
	fmt.Printf("Всего времени   : %v\n", duration)
	fmt.Printf("Успешных запросов: %d\n", atomic.LoadInt64(&totalSuccess))
	fmt.Printf("Ошибок          : %d\n", atomic.LoadInt64(&totalFailed))
	if duration.Seconds() > 0 {
		fmt.Printf("Пропускная способность: %.1f req/sec\n",
			float64(atomic.LoadInt64(&totalSuccess)+atomic.LoadInt64(&totalFailed))/duration.Seconds())
	}
	fmt.Println("======================================================")
}
