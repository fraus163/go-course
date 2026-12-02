package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

// deriveKey converts an arbitrary user key/passphrase into a 32-byte AES-256 key
func deriveKey(passphrase string) []byte {
	hash := sha256.Sum256([]byte(passphrase))
	return hash[:]
}

// EncryptAES encrypts plaintext using AES-256-GCM with the provided passphrase.
// It returns a standard base64-encoded string containing [nonce (12 bytes) + ciphertext + tag (16 bytes)].
func EncryptAES(plaintext, passphrase string) (string, error) {
	if passphrase == "" {
		return "", errors.New("ключ шифрования не может быть пустым")
	}

	key := deriveKey(passphrase)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("ошибка создания AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("ошибка создания GCM: %w", err)
	}

	// Create random nonce (12 bytes for GCM)
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("ошибка генерации случайного nonce: %w", err)
	}

	// Encrypt and authenticate
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptAES decrypts a base64-encoded AES-256-GCM ciphertext using the provided passphrase.
func DecryptAES(encryptedBase64, passphrase string) (string, error) {
	if passphrase == "" {
		return "", errors.New("ключ шифрования не может быть пустым")
	}

	rawCiphertext, err := base64.StdEncoding.DecodeString(encryptedBase64)
	if err != nil {
		return "", fmt.Errorf("ошибка декодирования Base64: %w", err)
	}

	key := deriveKey(passphrase)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("ошибка создания AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("ошибка создания GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(rawCiphertext) < nonceSize {
		return "", errors.New("длина зашифрованных данных меньше размера nonce")
	}

	nonce, actualCiphertext := rawCiphertext[:nonceSize], rawCiphertext[nonceSize:]
	plaintextBytes, err := gcm.Open(nil, nonce, actualCiphertext, nil)
	if err != nil {
		return "", fmt.Errorf("ошибка расшифровки (неверный ключ или повреждённые данные): %w", err)
	}

	return string(plaintextBytes), nil
}
