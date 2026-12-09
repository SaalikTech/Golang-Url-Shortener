package middleware

import (
	"testing"
)

func TestGenerateAndParseJWT(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-that-is-at-least-32-characters-long")
	token, err := GenerateJWT(42)
	if err != nil {
		t.Fatalf("GenerateJWT() error = %v", err)
	}
	claims, err := ParseJWT(token)
	if err != nil {
		t.Fatalf("ParseJWT() error = %v", err)
	}
	if claims.UserID != 42 {
		t.Fatalf("user ID = %d, want 42", claims.UserID)
	}
	if _, err := ParseJWT(token + "invalid"); err == nil {
		t.Fatal("ParseJWT() accepted a modified token")
	}
}

func TestGenerateJWTRequiresStrongSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "too-short")
	if _, err := GenerateJWT(1); err == nil {
		t.Fatal("GenerateJWT() accepted a short secret")
	}
}
