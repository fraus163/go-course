package main

import (
	"testing"
)

func TestComputeHash(t *testing.T) {
	tests := []struct {
		algo     string
		input    string
		expected string
	}{
		{
			algo:     "SHA-256",
			input:    "hello world",
			expected: "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
		},
		{
			algo:     "MD5",
			input:    "hello world",
			expected: "5eb63bbbe01eeed093cb22bb8f5acdc3",
		},
		{
			algo:     "SHA-512",
			input:    "hello world",
			expected: "309ecc489c12d6eb4cc40f50c902f2b4d0ed77ee511a7c7a9bcd3ca86d4cd86f989dd35bc5ff499670da34255b45b0cfd830e81f605dcf7dc5542e93ae9cd76f",
		},
		{
			algo:     "SHA-1",
			input:    "hello world",
			expected: "2aae6c35c94fcfb415dbe95f408b9ce91ee846ed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.algo, func(t *testing.T) {
			got, err := ComputeHash(tc.algo, tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.expected {
				t.Errorf("algo %s: expected %s, got %s", tc.algo, tc.expected, got)
			}
		})
	}
}

func TestVerifyHash(t *testing.T) {
	input := "Go Cryptography Lab 10"
	hashSha256, err := ComputeHash("SHA-256", input)
	if err != nil {
		t.Fatalf("failed to compute hash: %v", err)
	}

	// Valid hash verification
	valid, err := VerifyHash("SHA-256", input, hashSha256)
	if err != nil || !valid {
		t.Errorf("expected valid verification, got valid=%v, err=%v", valid, err)
	}

	// Valid hash with uppercase should also match
	valid, err = VerifyHash("SHA-256", input, "  "+hashSha256+"  ")
	if err != nil || !valid {
		t.Errorf("expected trimmed hash verification to succeed")
	}

	// Tampered input verification
	valid, err = VerifyHash("SHA-256", "Tampered string", hashSha256)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if valid {
		t.Errorf("expected invalid verification for tampered string")
	}

	// Wrong hash format/value
	valid, err = VerifyHash("SHA-256", input, "0000000000000000000000000000000000000000000000000000000000000000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if valid {
		t.Errorf("expected invalid verification for fake hash")
	}

	// Unsupported algorithm
	_, err = VerifyHash("UNKNOWN_ALGO", input, "123")
	if err == nil {
		t.Errorf("expected error for unknown algorithm")
	}
}
