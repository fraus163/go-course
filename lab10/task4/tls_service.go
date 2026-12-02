package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
)

// ServerTLSConfig creates a *tls.Config for the server enforcing mTLS (mutual authentication)
func ServerTLSConfig(serverCertPEM, serverKeyPEM, caCertPEM []byte) (*tls.Config, error) {
	cert, err := tls.X509KeyPair(serverCertPEM, serverKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("ошибка загрузки сертификата сервера: %w", err)
	}

	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(caCertPEM) {
		return nil, errors.New("не удалось добавить CA сертификат в пул сервера")
	}

	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert, // Требовать и проверять сертификат клиента (mTLS)
		ClientCAs:    caPool,
		MinVersion:   tls.VersionTLS12,
	}, nil
}

// ClientTLSConfig creates a *tls.Config for the client to verify server cert and present client cert
func ClientTLSConfig(clientCertPEM, clientKeyPEM, caCertPEM []byte) (*tls.Config, error) {
	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(caCertPEM) {
		return nil, errors.New("не удалось добавить CA сертификат в пул клиента")
	}

	cfg := &tls.Config{
		RootCAs:    caPool,        // Проверка сертификата сервера доверенным CA
		ServerName: "localhost",   // Проверка имени хоста в сертификате сервера
		MinVersion: tls.VersionTLS12,
	}

	// If client cert is provided, configure mTLS client certificate
	if len(clientCertPEM) > 0 && len(clientKeyPEM) > 0 {
		cert, err := tls.X509KeyPair(clientCertPEM, clientKeyPEM)
		if err != nil {
			return nil, fmt.Errorf("ошибка загрузки сертификата клиента: %w", err)
		}
		cfg.Certificates = []tls.Certificate{cert}
	}

	return cfg, nil
}

// HandleTLSServerConn processes an incoming TLS connection on the server
func HandleTLSServerConn(conn net.Conn) {
	defer conn.Close()

	tlsConn, ok := conn.(*tls.Conn)
	if !ok {
		fmt.Printf("[Сервер] Подключение не является TLS\n")
		return
	}

	// Perform handshake to extract peer certificates
	if err := tlsConn.Handshake(); err != nil {
		fmt.Printf("[Сервер] Ошибка TLS Handshake: %v\n", err)
		return
	}

	state := tlsConn.ConnectionState()
	clientName := "Неизвестно"
	if len(state.PeerCertificates) > 0 {
		clientName = state.PeerCertificates[0].Subject.CommonName
	}
	fmt.Printf("[Сервер] mTLS соединение установлено! Клиент: %s (TLS %x, CipherSuite: %x)\n",
		clientName, state.Version, state.CipherSuite)

	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Printf("[Сервер] Клиент %s отключился\n", clientName)
			} else {
				fmt.Printf("[Сервер] Ошибка чтения: %v\n", err)
			}
			return
		}
		line = strings.TrimSpace(line)
		fmt.Printf("[Сервер] Получено защищённое сообщение от %s: %s\n", clientName, line)

		// Echo back secured response
		response := fmt.Sprintf("ACK: Сообщение получено безопасно (TLS channel): %s\n", line)
		if _, err := conn.Write([]byte(response)); err != nil {
			fmt.Printf("[Сервер] Ошибка отправки: %v\n", err)
			return
		}
	}
}

// SendMessageOverTLS connects to server, verifies its cert, performs mTLS handshake and exchanges data
func SendMessageOverTLS(addr string, clientCfg *tls.Config, message string) (string, error) {
	conn, err := tls.Dial("tcp", addr, clientCfg)
	if err != nil {
		return "", fmt.Errorf("ошибка подключения TLS: %w", err)
	}
	defer conn.Close()

	// Verify server cert
	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		return "", errors.New("сервер не предоставил сертификат")
	}
	serverCert := state.PeerCertificates[0]
	_ = serverCert // Verified by tls.Dial against RootCAs and ServerName

	// Send message
	if _, err := fmt.Fprintf(conn, "%s\n", message); err != nil {
		return "", fmt.Errorf("ошибка отправки данных: %w", err)
	}

	// Read response
	reader := bufio.NewReader(conn)
	resp, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("ошибка получения ответа: %w", err)
	}

	return strings.TrimSpace(resp), nil
}
