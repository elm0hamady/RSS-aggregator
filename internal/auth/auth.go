package auth

import (
	"net/http"
	"strings"
	"errors"
)

func GetAPIKeyFromHeader(header *http.Header) (string, error) {
	authHeader := header.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("Authorization header is missing")
	}
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "ApiKey" {
		return "", errors.New("Invalid Authorization header format")
	}
	return parts[1], nil
}