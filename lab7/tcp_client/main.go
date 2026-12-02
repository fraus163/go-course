package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

const serverAddr = "localhost:8080"

func main() {
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		log.Fatalf("Ошибка подключения к серверу: %v", err)
	}
	defer conn.Close()

	fmt.Printf("Подключено к %s. Введите сообщение: ", serverAddr)
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	text := scanner.Text()

	// Отправка строки с символом перевода строки
	_, err = fmt.Fprintf(conn, "%s\n", text)
	if err != nil {
		log.Fatalf("Ошибка отправки данных: %v", err)
	}

	// Ожидание ответа от сервера
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatalf("Ошибка чтения ответа от сервера: %v", err)
	}

	fmt.Printf("[Ответ от сервера]: %s", reply)
	fmt.Println("Соединение закрыто.")
}
