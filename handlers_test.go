package handlers

import "testing"

func TestNewCode(t *testing.T) {
	code, err := newCode()
	if err != nil {
		t.Fatalf("newCode() error = %v", err)
	}
	if len(code) != 8 {
		t.Fatalf("code length = %d, want 8", len(code))
	}
	if _, err := newCode(); err != nil {
		t.Fatalf("second newCode() error = %v", err)
	}
}
