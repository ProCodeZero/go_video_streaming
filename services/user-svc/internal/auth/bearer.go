package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	authString := headers.Get("Authorization")

	if authString == "" {
		return "", errors.New("Authorization header was not found")
	}

	tokenString := strings.TrimPrefix(authString, "Bearer ")

	if strings.Contains(tokenString, "Bearer ") {
		return "", errors.New("Cannot cut 'Bearer ' prefix")
	}

	return tokenString, nil
}
