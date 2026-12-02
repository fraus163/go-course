package main

import (
	"bufio"
	"crypto/tls"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const defaultCertsDir = "certs"

func ensureCerts(certsDir string) (*CertBundle, error) {
	caPath := filepath.Join(certsDir, "ca.crt")
	if _, err := os.Stat(caPath); err == nil {
		caCert, _ := os.ReadFile(filepath.Join(certsDir, "ca.crt"))
		caKey, _ := os.ReadFile(filepath.Join(certsDir, "ca.key"))
		serverCert, _ := os.ReadFile(filepath.Join(certsDir, "server.crt"))
		serverKey, _ := os.ReadFile(filepath.Join(certsDir, "server.key"))
		clientCert, _ := os.ReadFile(filepath.Join(certsDir, "client.crt"))
		clientKey, _ := os.ReadFile(filepath.Join(certsDir, "client.key"))
		return &CertBundle{
			CACertPEM:     caCert,
			CAKeyPEM:      caKey,
			ServerCertPEM: serverCert,
			ServerKeyPEM:  serverKey,
			ClientCertPEM: clientCert,
			ClientKeyPEM:  clientKey,
		}, nil
	}

	fmt.Println("[*] Сертификаты не найдены, автоматическая генерация CA, сертификата сервера и клиента...")
	bundle, err := GenerateAllCerts()
	if err != nil {
		return nil, err
	}
	if err := bundle.SaveToDir(certsDir); err != nil {
		return nil, err
	}
	fmt.Printf("[+] Сертификаты сгенерированы и сохранены в директорию '%s'\n", certsDir)
	return bundle, nil
}

func runServer(addr string, certsDir string) {
	bundle, err := ensureCerts(certsDir)
	if err != nil {
		fmt.Printf("Ошибка подготовки сертификатов: %v\n", err)
		os.Exit(1)
	}

	serverCfg, err := ServerTLSConfig(bundle.ServerCertPEM, bundle.ServerKeyPEM, bundle.CACertPEM)
	if err != nil {
		fmt.Printf("Ошибка конфигурации TLS сервера: %v\n", err)
		os.Exit(1)
	}

	listener, err := tls.Listen("tcp", addr, serverCfg)
	if err != nil {
		fmt.Printf("Ошибка запуска сервера на %s: %v\n", addr, err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Printf("====================================================\n")
	fmt.Printf("  Защищённый TCP TLS Сервер запущен на %s\n", addr)
	fmt.Printf("  Взаимная аутентификация (mTLS): ВКЛЮЧЕНА (RequireAndVerifyClientCert)\n")
	fmt.Printf("====================================================\n")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Ошибка Accept: %v\n", err)
			continue
		}
		go HandleTLSServerConn(conn)
	}
}

func runClient(addr string, certsDir string, message string) {
	bundle, err := ensureCerts(certsDir)
	if err != nil {
		fmt.Printf("Ошибка подготовки сертификатов: %v\n", err)
		os.Exit(1)
	}

	clientCfg, err := ClientTLSConfig(bundle.ClientCertPEM, bundle.ClientKeyPEM, bundle.CACertPEM)
	if err != nil {
		fmt.Printf("Ошибка конфигурации TLS клиента: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("[Клиент] Установка защищённого mTLS соединения с %s...\n", addr)
	resp, err := SendMessageOverTLS(addr, clientCfg, message)
	if err != nil {
		fmt.Printf("[Клиент] Ошибка mTLS соединения: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("[Клиент] УСПЕХ! Ответ от защищённого сервера:\n  %s\n", resp)
}

func runDemo() {
	fmt.Println("========================================================")
	fmt.Println("  ДЕМОНСТРАЦИЯ ЗАЩИЩЁННОГО КАНАЛА С TLS И ВЗАИМНОЙ АУТЕНТИФИКАЦИЕЙ (mTLS)")
	fmt.Println("========================================================")

	bundle, err := GenerateAllCerts()
	if err != nil {
		fmt.Printf("Ошибка генерации сертификатов: %v\n", err)
		return
	}

	serverCfg, _ := ServerTLSConfig(bundle.ServerCertPEM, bundle.ServerKeyPEM, bundle.CACertPEM)
	listener, err := tls.Listen("tcp", "127.0.0.1:0", serverCfg)
	if err != nil {
		fmt.Printf("Ошибка запуска TLS сервера: %v\n", err)
		return
	}
	defer listener.Close()
	addr := listener.Addr().String()

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go HandleTLSServerConn(conn)
		}
	}()

	time.Sleep(100 * time.Millisecond)

	// 1. Authorized client with valid mTLS cert
	fmt.Println("\n[ТЕСТ 1] Авторизованный клиент с валидным сертификатом (mTLS):")
	clientCfg, _ := ClientTLSConfig(bundle.ClientCertPEM, bundle.ClientKeyPEM, bundle.CACertPEM)
	resp, err := SendMessageOverTLS(addr, clientCfg, "Секретный банковский перевод #1001")
	if err != nil {
		fmt.Printf("  [-] Ошибка: %v\n", err)
	} else {
		fmt.Printf("  [+] УСПЕХ: Соединение установлено, ответ получен:\n      \"%s\"\n", resp)
	}

	// 2. Client without certificate
	fmt.Println("\n[ТЕСТ 2] Клиент БЕЗ сертификата пытается подключиться:")
	noCertCfg, _ := ClientTLSConfig(nil, nil, bundle.CACertPEM)
	_, err = SendMessageOverTLS(addr, noCertCfg, "Попытка без сертификата")
	if err != nil {
		fmt.Printf("  [!] ЗАБЛОКИРОВАНО СЕРВЕРОМ: %v\n", err)
	} else {
		fmt.Println("  [-] Ошибка: сервер пропустил клиента без сертификата!")
	}

	// 3. Rogue client with self-signed untrusted cert
	fmt.Println("\n[ТЕСТ 3] Злоумышленник с самоподписанным сертификатом (не из нашего CA):")
	rogueCert, rogueKey, _ := GenerateRogueClientCert()
	rogueCfg, _ := ClientTLSConfig(rogueCert, rogueKey, bundle.CACertPEM)
	_, err = SendMessageOverTLS(addr, rogueCfg, "Атака самоподписанным сертификатом")
	if err != nil {
		fmt.Printf("  [!] ЗАБЛОКИРОВАНО СЕРВЕРОМ: %v\n", err)
	} else {
		fmt.Println("  [-] Ошибка: сервер принял недоверенный сертификат!")
	}

	// 4. Plain unencrypted TCP connection
	fmt.Println("\n[ТЕСТ 4] Попытка подключения открытым TCP без шифрования (Plaintext):")
	plainConn, err := net.DialTimeout("tcp", addr, time.Second)
	if err == nil {
		_, _ = plainConn.Write([]byte("Нешифрованные данные\n"))
		buf := make([]byte, 128)
		_ = plainConn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		_, readErr := plainConn.Read(buf)
		if readErr != nil {
			fmt.Printf("  [!] СЕРВЕР СБРОСИЛ СОЕДИНЕНИЕ: Plaintext соединение отклонено: %v\n", readErr)
		}
		plainConn.Close()
	}

	fmt.Println("\n========================================================")
	fmt.Println("  ДЕМОНСТРАЦИЯ mTLS ЗАВЕРШЕНА УСПЕШНО!")
	fmt.Println("========================================================")
}

func main() {
	role := flag.String("role", "", "Роль: server, client, gencerts или demo")
	addr := flag.String("addr", "127.0.0.1:8443", "Адрес сервера")
	certsDir := flag.String("certs", defaultCertsDir, "Каталог сертификатов")
	msg := flag.String("msg", "Привет от защищённого mTLS клиента!", "Сообщение для отправки")
	flag.Parse()

	switch strings.ToLower(*role) {
	case "server":
		runServer(*addr, *certsDir)
	case "client":
		runClient(*addr, *certsDir, *msg)
	case "gencerts":
		bundle, err := GenerateAllCerts()
		if err != nil {
			fmt.Printf("Ошибка генерации сертификатов: %v\n", err)
			os.Exit(1)
		}
		if err := bundle.SaveToDir(*certsDir); err != nil {
			fmt.Printf("Ошибка сохранения: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Сертификаты успешно сгенерированы в каталог: %s\n", *certsDir)
	case "demo":
		runDemo()
	default:
		// Interactive mode
		reader := bufio.NewReader(os.Stdin)
		fmt.Println("==================================================================")
		fmt.Println("    Лабораторная работа 10 - Задание 4: Защищённый канал TLS (mTLS)")
		fmt.Println("==================================================================")
		for {
			fmt.Println("\nВыберите действие:")
			fmt.Println("1. Запустить автоматическую демонстрацию mTLS (все проверки безопасности)")
			fmt.Println("2. Сгенерировать сертификаты (CA, Server, Client)")
			fmt.Println("3. Запустить TLS Сервер на 127.0.0.1:8443")
			fmt.Println("4. Запустить TLS Клиент и отправить сообщение")
			fmt.Println("5. Выход")
			fmt.Print("Ваш выбор (1-5): ")

			choice, _ := reader.ReadString('\n')
			choice = strings.TrimSpace(choice)

			switch choice {
			case "1":
				runDemo()
			case "2":
				bundle, err := GenerateAllCerts()
				if err != nil {
					fmt.Printf("Ошибка: %v\n", err)
					continue
				}
				_ = bundle.SaveToDir(*certsDir)
				fmt.Printf("[+] Сертификаты созданы в директории '%s'\n", *certsDir)
			case "3":
				runServer(*addr, *certsDir)
			case "4":
				fmt.Print("Введите сообщение: ")
				clientMsg, _ := reader.ReadString('\n')
				clientMsg = strings.TrimRight(clientMsg, "\r\n")
				if clientMsg == "" {
					clientMsg = "Тестовое защищённое сообщение"
				}
				runClient(*addr, *certsDir, clientMsg)
			case "5":
				fmt.Println("Выход.")
				return
			default:
				fmt.Println("Неверный ввод.")
			}
		}
	}
}
