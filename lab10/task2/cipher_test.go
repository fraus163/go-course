package main

import (
	"testing"
)

func TestAESEncryptionDecryption(t *testing.T) {
	cases := []struct {
		name      string
		plaintext string
		key       string
	}{
		{
			name:      "Simple English",
			plaintext: "Secret message for AES!",
			key:       "my-super-secret-key-123",
		},
		{
			name:      "Russian Text",
			plaintext: "Секретное сообщение для лабораторной работы №10 по криптографии",
			key:       "пароль-для-шифрования-2026",
		},
		{
			name:      "Special characters and emojis",
			plaintext: "Special tokens: !@#$%^&*()_+{}[]|\":;?/>.<, ~` 👍🔒🔑",
			key:       "key!🔑",
		},
		{
			name:      "Empty plaintext",
			plaintext: "",
			key:       "some-key",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			encrypted, err := EncryptAES(tc.plaintext, tc.key)
			if err != nil {
				t.Fatalf("encryption failed: %v", err)
			}
			if encrypted == "" {
				t.Fatalf("expected non-empty encrypted string")
			}

			decrypted, err := DecryptAES(encrypted, tc.key)
			if err != nil {
				t.Fatalf("decryption failed: %v", err)
			}
			if decrypted != tc.plaintext {
				t.Errorf("expected %q, got %q", tc.plaintext, decrypted)
			}
		})
	}
}

func TestAESWrongKey(t *testing.T) {
	plaintext := "Top secret data"
	correctKey := "correct-horse-battery-staple"
	wrongKey := "wrong-password"

	encrypted, err := EncryptAES(plaintext, correctKey)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	_, err = DecryptAES(encrypted, wrongKey)
	if err == nil {
		t.Errorf("expected error when decrypting with wrong key, but got nil")
	}
}

func TestAESTamperedCiphertext(t *testing.T) {
	plaintext := "Data to protect from modification"
	key := "secure_key"

	encrypted, err := EncryptAES(plaintext, key)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	// Tamper ciphertext
	runes := []rune(encrypted)
	if len(runes) > 10 {
		if runes[10] == 'A' {
			runes[10] = 'B'
		} else {
			runes[10] = 'A'
		}
	}
	tampered := string(runes)

	_, err = DecryptAES(tampered, key)
	if err == nil {
		t.Errorf("expected authentication/integrity error on tampered ciphertext")
	}
}

func TestAESEmptyKey(t *testing.T) {
	_, err := EncryptAES("text", "")
	if err == nil {
		t.Errorf("expected error for empty key on encrypt")
	}

	_, err = DecryptAES("somebase64", "")
	if err == nil {
		t.Errorf("expected error for empty key on decrypt")
	}
}

func TestRandomNoncesProduceDifferentCiphertexts(t *testing.T) {
	text := "Same text"
	key := "same-key"

	c1, err1 := EncryptAES(text, key)
	c2, err2 := EncryptAES(text, key)
	if err1 != nil || err2 != nil {
		t.Fatalf("encryption failed: %v, %v", err1, err2)
	}

	// Due to random nonce, ciphertexts must differ
	if c1 == c2 {
		t.Errorf("two encryptions of the same plaintext with same key produced identical ciphertext; nonces must be unique")
	}

	// Both should decrypt back to same plaintext
	d1, _ := DecryptAES(c1, key)
	d2, _ := DecryptAES(c2, key)
	if d1 != text || d2 != text {
		t.Errorf("decryptions did not match original text")
	}
}
