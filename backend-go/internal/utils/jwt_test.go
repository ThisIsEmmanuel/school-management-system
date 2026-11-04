package utils

import (
	"testing"
	"time"
)

func TestGenerateAndVerifyToken(t *testing.T) {
	token, err := GenerateToken("test-secret", 7, "teacher@school.com", "teacher", time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken returned an error: %v", err)
	}

	claims, err := VerifyToken("test-secret", token)
	if err != nil {
		t.Fatalf("VerifyToken returned an error: %v", err)
	}
	if claims.UserID != 7 || claims.Role != "teacher" || claims.Email != "teacher@school.com" {
		t.Errorf("unexpected claims: %+v", claims)
	}
}

func TestVerifyTokenWrongSecret(t *testing.T) {
	token, err := GenerateToken("right-secret", 1, "a@b.com", "admin", time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken returned an error: %v", err)
	}

	if _, err := VerifyToken("wrong-secret", token); err == nil {
		t.Error("a token signed with another secret was accepted")
	}
}

func TestVerifyTokenExpired(t *testing.T) {
	token, err := GenerateToken("test-secret", 1, "a@b.com", "admin", -time.Minute)
	if err != nil {
		t.Fatalf("GenerateToken returned an error: %v", err)
	}

	if _, err := VerifyToken("test-secret", token); err == nil {
		t.Error("an expired token was accepted")
	}
}
