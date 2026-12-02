package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
)

// GenerateRSAKeyPair generates an RSA private and public key of specified bit size (e.g. 2048)
func GenerateRSAKeyPair(bits int) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	if bits < 1024 {
		bits = 2048
	}
	privKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, nil, fmt.Errorf("ошибка генерации RSA ключей: %w", err)
	}
	return privKey, &privKey.PublicKey, nil
}

// SavePrivateKeyToFile saves RSA private key to a PEM-encoded file
func SavePrivateKeyToFile(filepath string, priv *rsa.PrivateKey) error {
	privBytes := x509.MarshalPKCS1PrivateKey(priv)
	block := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privBytes,
	}
	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("не удалось создать файл закрытого ключа: %w", err)
	}
	defer file.Close()

	if err := pem.Encode(file, block); err != nil {
		return fmt.Errorf("ошибка записи закрытого ключа в PEM: %w", err)
	}
	return nil
}

// SavePublicKeyToFile saves RSA public key to a PEM-encoded file
func SavePublicKeyToFile(filepath string, pub *rsa.PublicKey) error {
	pubBytes, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return fmt.Errorf("ошибка маршалинга открытого ключа: %w", err)
	}
	block := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	}
	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("не удалось создать файл открытого ключа: %w", err)
	}
	defer file.Close()

	if err := pem.Encode(file, block); err != nil {
		return fmt.Errorf("ошибка записи открытого ключа в PEM: %w", err)
	}
	return nil
}

// LoadPrivateKeyFromFile loads RSA private key from a PEM file
func LoadPrivateKeyFromFile(filepath string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать файл закрытого ключа: %w", err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("не удалось декодировать PEM блок закрытого ключа")
	}

	// Try PKCS1
	if priv, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return priv, nil
	}

	// Try PKCS8
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("не удалось распарсить закрытый ключ: %w", err)
	}
	rsaPriv, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("ключ в файле не является RSA закрытым ключом")
	}
	return rsaPriv, nil
}

// LoadPublicKeyFromFile loads RSA public key from a PEM file
func LoadPublicKeyFromFile(filepath string) (*rsa.PublicKey, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать файл открытого ключа: %w", err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("не удалось декодировать PEM блок открытого ключа")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		// Try PKCS1 public key format
		if pubPKCS1, errPKCS1 := x509.ParsePKCS1PublicKey(block.Bytes); errPKCS1 == nil {
			return pubPKCS1, nil
		}
		return nil, fmt.Errorf("не удалось распарсить открытый ключ: %w", err)
	}

	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("ключ в файле не является RSA открытым ключом")
	}
	return rsaPub, nil
}

// SignMessage signs message with RSA private key using SHA-256 and PSS padding.
// Returns Base64-encoded signature.
func SignMessage(priv *rsa.PrivateKey, message string) (string, error) {
	hashed := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPSS(rand.Reader, priv, crypto.SHA256, hashed[:], nil)
	if err != nil {
		return "", fmt.Errorf("ошибка создания цифровой подписи: %w", err)
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

// VerifySignature verifies Base64-encoded PSS signature with RSA public key and message.
func VerifySignature(pub *rsa.PublicKey, message string, signatureBase64 string) (bool, error) {
	sigBytes, err := base64.StdEncoding.DecodeString(signatureBase64)
	if err != nil {
		return false, fmt.Errorf("ошибка декодирования Base64 подписи: %w", err)
	}
	hashed := sha256.Sum256([]byte(message))
	err = rsa.VerifyPSS(pub, crypto.SHA256, hashed[:], sigBytes, nil)
	if err != nil {
		return false, nil // Signature is invalid
	}
	return true, nil
}
