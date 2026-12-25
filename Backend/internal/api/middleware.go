package api

import (
	"log"
	"net/http"
	"strings"

	"DockDeck/backend/internal/auth"
)

func requireToken(nextHandler http.HandlerFunc) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		tokenString, hasBearerPrefix := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
		if !hasBearerPrefix {
			http.Error(response, "Anmeldung erforderlich", http.StatusUnauthorized)
			return
		}

		err := auth.VerifyToken(tokenString)
		if err != nil {
			log.Printf("require token: %v", err)
			http.Error(response, "Anmeldung erforderlich", http.StatusUnauthorized)
			return
		}

		nextHandler(response, request)
	}
}
