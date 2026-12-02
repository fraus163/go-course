package main

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"strings"
	"testing"
	"time"
)

func startTestTLSServer(t *testing.T, bundle *CertBundle) (string, func()) {
	serverCfg, err := ServerTLSConfig(bundle.ServerCertPEM, bundle.ServerKeyPEM, bundle.CACertPEM)
	if err != nil {
		t.Fatalf("failed to create server TLS config: %v", err)
	}

	listener, err := tls.Listen("tcp", "127.0.0.1:0", serverCfg)
	if err != nil {
		t.Fatalf("failed to start TLS listener: %v", err)
	}

	addr := listener.Addr().String()

	stopCh := make(chan struct{})
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-stopCh:
					return
				default:
					return
				}
			}
			go HandleTLSServerConn(conn)
		}
	}()

	cleanup := func() {
		close(stopCh)
		listener.Close()
	}

	return addr, cleanup
}

func TestMutualTLS_Success(t *testing.T) {
	bundle, err := GenerateAllCerts()
	if err != nil {
		t.Fatalf("failed to generate certs: %v", err)
	}

	addr, cleanup := startTestTLSServer(t, bundle)
	defer cleanup()

	// Client with valid cert signed by CA
	clientCfg, err := ClientTLSConfig(bundle.ClientCertPEM, bundle.ClientKeyPEM, bundle.CACertPEM)
	if err != nil {
		t.Fatalf("failed to create client TLS config: %v", err)
	}

	response, err := SendMessageOverTLS(addr, clientCfg, "Hello secure TLS server!")
	if err != nil {
		t.Fatalf("unexpected error over TLS: %v", err)
	}

	if !strings.Contains(response, "Hello secure TLS server!") {
		t.Errorf("unexpected server response: %q", response)
	}
}

func TestMutualTLS_Rejected_NoClientCert(t *testing.T) {
	bundle, err := GenerateAllCerts()
	if err != nil {
		t.Fatalf("failed to generate certs: %v", err)
	}

	addr, cleanup := startTestTLSServer(t, bundle)
	defer cleanup()

	// Client has CA to verify server, but does NOT provide its own client certificate
	clientCfg, err := ClientTLSConfig(nil, nil, bundle.CACertPEM)
	if err != nil {
		t.Fatalf("failed to create client TLS config: %v", err)
	}

	_, err = SendMessageOverTLS(addr, clientCfg, "I have no client cert")
	if err == nil {
		t.Errorf("expected mTLS handshake to fail when client certificate is missing, but it succeeded")
	}
}

func TestMutualTLS_Rejected_UntrustedClientCert(t *testing.T) {
	bundle, err := GenerateAllCerts()
	if err != nil {
		t.Fatalf("failed to generate certs: %v", err)
	}

	addr, cleanup := startTestTLSServer(t, bundle)
	defer cleanup()

	// Rogue client cert (self-signed, not signed by Lab CA)
	rogueCertPEM, rogueKeyPEM, err := GenerateRogueClientCert()
	if err != nil {
		t.Fatalf("failed to generate rogue cert: %v", err)
	}

	clientCfg, err := ClientTLSConfig(rogueCertPEM, rogueKeyPEM, bundle.CACertPEM)
	if err != nil {
		t.Fatalf("failed to create client config: %v", err)
	}

	_, err = SendMessageOverTLS(addr, clientCfg, "Rogue client attempting connection")
	if err == nil {
		t.Errorf("expected mTLS handshake to fail for untrusted client certificate, but it succeeded")
	}
}

func TestMutualTLS_Rejected_UntrustedServerCert(t *testing.T) {
	bundle, err := GenerateAllCerts()
	if err != nil {
		t.Fatalf("failed to generate certs: %v", err)
	}

	addr, cleanup := startTestTLSServer(t, bundle)
	defer cleanup()

	// Client uses empty RootCAs pool (does not trust server's CA)
	emptyPool := x509.NewCertPool()
	clientCert, _ := tls.X509KeyPair(bundle.ClientCertPEM, bundle.ClientKeyPEM)
	clientCfg := &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      emptyPool, // Server CA not trusted!
		ServerName:   "localhost",
	}

	_, err = SendMessageOverTLS(addr, clientCfg, "Should fail server cert verification")
	if err == nil {
		t.Errorf("expected client to reject untrusted server certificate, but it succeeded")
	}
}

func TestPlainTCPClient_Rejected(t *testing.T) {
	bundle, err := GenerateAllCerts()
	if err != nil {
		t.Fatalf("failed to generate certs: %v", err)
	}

	addr, cleanup := startTestTLSServer(t, bundle)
	defer cleanup()

	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("failed to dial: %v", err)
	}
	defer conn.Close()

	// Sending plain text without TLS handshake
	_, _ = conn.Write([]byte("Plain unencrypted text\n"))
	buf := make([]byte, 256)
	_ = conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	n, readErr := conn.Read(buf)
	if readErr == nil && n > 0 {
		t.Errorf("expected server to reject plain unencrypted TCP connection, but read %d bytes", n)
	}
}
