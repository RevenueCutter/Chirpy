package auth

import (
	"fmt"
	"strings"
	"net/http"
	"github.com/alexedwards/argon2id"
)

func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", fmt.Errorf("Couldn't hash password: %w", err)
	}

	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, fmt.Errorf("Couldn't compare password and hash: %w", err)
	}

	return match, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	headerString := headers.Get("Authorization")
	if headerString == "" {
		return "", fmt.Errorf("no auth header included in request")
	}

	parts := strings.Split(headerString, " ")
	if len(parts) < 2 || parts[0] != "Bearer" {
		return "", fmt.Errorf("authorization header is malformed")
	}

	return parts[1], nil
}

func GetAPIKey(headers http.Header) (string, error) {
	headerString := headers.Get("Authorization")
	if headerString == "" {
		return "", fmt.Errorf("no auth header included in request")
	}

	parts := strings.Split(headerString, " ")
	if len(parts) < 2 || parts[0] != "ApiKey" {
		return "", fmt.Errorf("authorization header is malformed")
	}

	return parts[1], nil
}
