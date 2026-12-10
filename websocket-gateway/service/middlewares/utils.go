package middlewares

import (
	"net/http"
	"strings"
)

// special utility that grabs authorization token directily from request
// containing "Bearer" prefix and validates it
func isValidToken(r *http.Request) bool {
	var token string

	authHeader := r.Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		token = strings.TrimPrefix(authHeader, "Bearer ")
	}

	return token == validAPIToken
}
