package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestTokenServiceCreateAndParse(t *testing.T) {
	tokenService := NewTokenService("test-secret")

	tokenString, err := tokenService.Create(43)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	got, err := tokenService.Parse(tokenString)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}

	if got != 43 {
		t.Errorf("user ID = %d, want %d", got, 43)
	}
}

func TestTokenServiceRejectsWrongSecret(t *testing.T) {
	issuer := NewTokenService("first-secret")
	verifier := NewTokenService("different-secret")

	tokenString, err := issuer.Create(43)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	_, err = verifier.Parse(tokenString)
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("err = %v, want %v", err, ErrInvalidToken)
	}
}

func TestTokenServiceRejectsExpiredToken(t *testing.T) {
	tokenService := NewTokenService("test-secret")

	expiredToken := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.RegisteredClaims{
			Subject:   "43",
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	)

	tokenString, err := expiredToken.SignedString(tokenService.secret)
	if err != nil {
		t.Fatalf("sign expired token: %v", err)
	}

	_, err = tokenService.Parse(tokenString)
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("err = %v, want %v", err, ErrInvalidToken)
	}
}

func TestTokenServiceRejectsInvalidSubject(t *testing.T) {
	tokenService := NewTokenService("test-secret")

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.RegisteredClaims{
			Subject:   "not-a-user-id",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	)

	tokenString, err := token.SignedString(tokenService.secret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	_, err = tokenService.Parse(tokenString)
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("err = %v, want %v", err, ErrInvalidToken)
	}
}

func TestTokenServiceRejectsMalformedToken(t *testing.T) {
	tokenService := NewTokenService("test-secret")

	_, err := tokenService.Parse("not-a-jwt-token")
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("err = %v, want %v", err, ErrInvalidToken)
	}
}

func TestTokenServiceRejectsUnexpectedSigningMethod(t *testing.T) {
	tokenService := NewTokenService("test-secret")

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS384,
		jwt.RegisteredClaims{
			Subject:   "43",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	)

	tokenString, err := token.SignedString(tokenService.secret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	_, err = tokenService.Parse(tokenString)
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("err = %v, want %v", err, ErrInvalidToken)
	}
}
