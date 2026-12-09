package utils

import "testing"

func TestHashAndComparePassword(t *testing.T) {
	password := "correct-horse-battery-staple"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if hash == password {
		t.Fatal("password hash must not equal plaintext password")
	}
	if err := ComparePasswords(password, hash); err != nil {
		t.Fatalf("ComparePasswords() rejected matching password: %v", err)
	}
	if err := ComparePasswords("wrong-password", hash); err == nil {
		t.Fatal("ComparePasswords() accepted an incorrect password")
	}
}
