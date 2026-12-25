package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecretKey = "test-secret-key-with-at-least-32-bytes"

func TestCreateAndVerifyToken(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecretKey)

	tokenString, err := CreateToken("adyan")
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyToken(tokenString); err != nil {
		t.Fatal(err)
	}

	t.Setenv("JWT_SECRET", "another-secret-key-with-at-least-32-bytes")
	if VerifyToken(tokenString) == nil {
		t.Fatal("token with a wrong signature was accepted")
	}
}

func TestVerifyTokenRejectsInvalidClaims(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecretKey)

	invalidClaims := map[string]jwt.MapClaims{
		"expired":            {"exp": time.Now().Add(-time.Hour).Unix()},
		"without expiration": {"username": "adyan"},
	}
	for testName, claims := range invalidClaims {
		tokenString, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecretKey))
		if err != nil {
			t.Fatal(err)
		}
		if VerifyToken(tokenString) == nil {
			t.Fatalf("token was accepted: %s", testName)
		}
	}
}

func TestCreateTokenWithoutSecretKey(t *testing.T) {
	t.Setenv("JWT_SECRET", "")

	if _, err := CreateToken("adyan"); err == nil {
		t.Fatal("token was created without a secret key")
	}
}

func TestHashAndCheckPassword(t *testing.T) {
	passwordHash, err := HashPassword("correct password")
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckPassword(passwordHash, "correct password"); err != nil {
		t.Fatal(err)
	}
	if CheckPassword(passwordHash, "wrong password") == nil {
		t.Fatal("wrong password was accepted")
	}
}
