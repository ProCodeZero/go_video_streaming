package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	authString := headers.Get("Authorization")
	if authString == "" {
		return "", errors.New("authorization header was not found")
	}
	tokenString := strings.TrimPrefix(authString, "Bearer ")
	if authString == tokenString {
		return "", errors.New("invalid authorization format")
	}
	return tokenString, nil
}
