package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const (
	tcpHost = "localhost"
	tcpPort = "8080"
)

func handleConnection(ctx context.Context, conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	defer conn.Close()

	// Завершаем соединение, если контекст сервера отменен
	go func() {
		<-ctx.Done()
		conn.Close()
	}()

	reader := bufio.NewReader(conn)
	message, err := reader.ReadString('\n')
	if err != nil {
		if errors.Is(err, net.ErrClosed) {
			return
		}
		log.Printf("[%s] Ошибка чтения: %v\n", conn.RemoteAddr(), err)
		return
	}

	fmt.Printf("[TCP Server] Получено от %s: %s", conn.RemoteAddr(), message)

	// Отправка подтверждения
	response := "Сообщение успешно получено сервером\n"
	_, err = conn.Write([]byte(response))
	if err != nil {
		log.Printf("[%s] Ошибка отправки ответа: %v\n", conn.RemoteAddr(), err)
	}
}

func main() {
	addr := net.JoinHostPort(tcpHost, tcpPort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
	defer listener.Close()

	log.Printf("TCP-сервер запущен на %s\n", addr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	// Горутина ожидания сигнала остановки
	go func() {
		<-ctx.Done()
		log.Println("\nПолучен сигнал остановки. Завершение работы listener...")
		listener.Close()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				// Остановка сервера по сигналу
				goto Shutdown
			default:
				log.Printf("Ошибка при приеме соединения: %v\n", err)
				continue
			}
		}

		wg.Add(1)
		go handleConnection(ctx, conn, &wg)
	}

Shutdown:
	log.Println("Ожидание завершения обработки активных клиентов...")

	// Таймаут на завершение оставшихся соединений
	c := make(chan struct{})
	go func() {
		defer close(c)
		wg.Wait()
	}()

	select {
	case <-c:
		log.Println("Все активные соединения успешно закрыты.")
	case <-time.After(5 * time.Second):
		log.Println("Превышен таймаут ожидания соединений. Принудительный выход.")
	}
}
