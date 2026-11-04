package utils

import "testing"

func TestHashAndComparePassword(t *testing.T) {
	hash, err := HashPassword("secret123")
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}
	if hash == "secret123" {
		t.Fatal("the hash must not be the same as the plain password")
	}

	if err := ComparePassword(hash, "secret123"); err != nil {
		t.Errorf("the correct password was rejected: %v", err)
	}
	if err := ComparePassword(hash, "wrong-password"); err == nil {
		t.Error("a wrong password was accepted")
	}
}
