package main

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"hash"
	"strings"
)

// SupportedAlgorithms returns list of available hash algorithms
func SupportedAlgorithms() []string {
	return []string{"SHA-256", "MD5", "SHA-512", "SHA-1"}
}

// getHasher returns hash.Hash for specified algorithm name
func getHasher(algorithm string) (hash.Hash, error) {
	switch strings.ToUpper(strings.TrimSpace(algorithm)) {
	case "SHA-256", "SHA256":
		return sha256.New(), nil
	case "MD5":
		return md5.New(), nil
	case "SHA-512", "SHA512":
		return sha512.New(), nil
	case "SHA-1", "SHA1":
		return sha1.New(), nil
	default:
		return nil, fmt.Errorf("неподдерживаемый алгоритм: %s (доступны: SHA-256, MD5, SHA-512, SHA-1)", algorithm)
	}
}

// ComputeHash calculates hash for the input string using the specified algorithm
func ComputeHash(algorithm string, data string) (string, error) {
	h, err := getHasher(algorithm)
	if err != nil {
		return "", err
	}
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifyHash verifies if data matches expectedHash
func VerifyHash(algorithm string, data string, expectedHash string) (bool, error) {
	computed, err := ComputeHash(algorithm, data)
	if err != nil {
		return false, err
	}
	// Normalize expected hash
	expectedClean := strings.ToLower(strings.TrimSpace(expectedHash))
	computedClean := strings.ToLower(strings.TrimSpace(computed))

	// Constant time comparison to prevent timing attacks
	match := subtle.ConstantTimeCompare([]byte(expectedClean), []byte(computedClean)) == 1
	return match, nil
}
