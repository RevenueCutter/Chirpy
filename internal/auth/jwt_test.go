package auth

import (
    "testing"
    "time"
    "github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T) {
    userID := uuid.New()
    secret := "supersecret"

    token, err := MakeJWT(userID, secret, time.Hour)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    returnedID, err := ValidateJWT(token, secret)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if returnedID != userID {
        t.Errorf("expected %v, got %v", userID, returnedID)
    }
}

func TestMakeExpiredJWT(t *testing.T) {
	userID := uuid.New()
	secret := "Geheimnis"

	token, err := MakeJWT(userID, secret, -1 * time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	_, err = ValidateJWT(token, secret)
	if err == nil {
		t.Fatalf("expected error for expired token, got nil")
	}
}

func TestWrongSecretJWT(t *testing.T) {
	userID := uuid.New()
	secret := "Gehemnis"

	token, err := MakeJWT(userID, secret, 2 * time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = ValidateJWT(token, "secret")
	if err == nil {
		t.Fatalf("expected error for wrong secret, got nil")
	}
}
