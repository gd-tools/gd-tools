package protocol

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestCreatePassword_MinLength(t *testing.T) {
	pw := CreatePassword(1)
	if len(pw) < MinLength {
		t.Fatalf("expected password length >= %d, got %d", MinLength, len(pw))
	}
}

func TestCreatePassword_Charset(t *testing.T) {
	pw := CreatePassword(64)

	const charset = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	for _, ch := range pw {
		if !strings.ContainsRune(charset, ch) {
			t.Fatalf("password contains invalid character: %q", ch)
		}
	}
}

func TestGenerateBcrypt(t *testing.T) {
	hash, err := GenerateBcrypt("secret123")
	if err != nil {
		t.Fatalf("GenerateBcrypt returned error: %v", err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("secret123")); err != nil {
		t.Fatalf("bcrypt hash does not match password: %v", err)
	}
}

func TestGenerateBcrypt_EmptyPassword(t *testing.T) {
	_, err := GenerateBcrypt("")
	if err == nil {
		t.Fatal("expected error for empty password")
	}
}
