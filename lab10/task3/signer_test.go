package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRSAKeyGenerationAndFilePersistence(t *testing.T) {
	tempDir := t.TempDir()
	privPath := filepath.Join(tempDir, "test_private.pem")
	pubPath := filepath.Join(tempDir, "test_public.pem")

	privKey, pubKey, err := GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatalf("key generation failed: %v", err)
	}

	if err := SavePrivateKeyToFile(privPath, privKey); err != nil {
		t.Fatalf("failed to save private key: %v", err)
	}

	if err := SavePublicKeyToFile(pubPath, pubKey); err != nil {
		t.Fatalf("failed to save public key: %v", err)
	}

	// Verify files exist and have content
	privData, err := os.ReadFile(privPath)
	if err != nil || len(privData) == 0 {
		t.Fatalf("private key file empty or missing")
	}

	pubData, err := os.ReadFile(pubPath)
	if err != nil || len(pubData) == 0 {
		t.Fatalf("public key file empty or missing")
	}

	// Load keys back
	loadedPriv, err := LoadPrivateKeyFromFile(privPath)
	if err != nil {
		t.Fatalf("failed to load private key: %v", err)
	}
	if loadedPriv.N.Cmp(privKey.N) != 0 {
		t.Errorf("loaded private key does not match original")
	}

	loadedPub, err := LoadPublicKeyFromFile(pubPath)
	if err != nil {
		t.Fatalf("failed to load public key: %v", err)
	}
	if loadedPub.N.Cmp(pubKey.N) != 0 {
		t.Errorf("loaded public key does not match original")
	}
}

func TestSignatureVerification(t *testing.T) {
	privKey, pubKey, err := GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatalf("key generation failed: %v", err)
	}

	msg := "Hello, this is a secure signed contract."
	sig, err := SignMessage(privKey, msg)
	if err != nil {
		t.Fatalf("sign message failed: %v", err)
	}

	// Valid verification
	valid, err := VerifySignature(pubKey, msg, sig)
	if err != nil {
		t.Fatalf("verification returned error: %v", err)
	}
	if !valid {
		t.Errorf("expected signature to be valid")
	}

	// Tampered message
	tamperedMsg := "Hello, this is a HACKED contract."
	validTampered, err := VerifySignature(pubKey, tamperedMsg, sig)
	if err != nil {
		t.Fatalf("verification returned error: %v", err)
	}
	if validTampered {
		t.Errorf("expected signature to be invalid for tampered message")
	}

	// Another key pair
	_, otherPub, _ := GenerateRSAKeyPair(2048)
	validOther, err := VerifySignature(otherPub, msg, sig)
	if err != nil {
		t.Fatalf("verification returned error: %v", err)
	}
	if validOther {
		t.Errorf("expected signature to be invalid when verified with different public key")
	}
}
