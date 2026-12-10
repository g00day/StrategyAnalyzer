package middlewares

import (
	"log"
	"net/http"
)

const validAPIToken = "TestToken1111"

// middleware that checks if the authorization token provided and valid
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// grab and validate API-token
		// in case if token is invalid send an unauthorized response
		if !isValidToken(r) {
			log.Println("The authorization token is invalid")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
