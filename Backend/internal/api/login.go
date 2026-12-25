package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"DockDeck/backend/internal/auth"
	"DockDeck/backend/internal/store"
)

const maximumLoginBodyBytes = 4096

const maximumPasswordBytes = 72

type userFinder interface {
	FindUserByUsername(ctx context.Context, username string) (store.User, error)
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

func handleLogin(users userFinder) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		var credentials loginRequest
		limitedBody := http.MaxBytesReader(response, request.Body, maximumLoginBodyBytes)
		err := json.NewDecoder(limitedBody).Decode(&credentials)
		if err != nil {
			http.Error(response, "Ungültige Anfrage", http.StatusBadRequest)
			return
		}
		if len(credentials.Password) > maximumPasswordBytes {
			writeInvalidCredentials(response)
			return
		}

		user, err := users.FindUserByUsername(request.Context(), credentials.Username)
		if errors.Is(err, store.ErrUserNotFound) {
			// Hashing anyway keeps the response time equal, so usernames cannot be guessed.
			_, err = auth.HashPassword(credentials.Password)
			if err != nil {
				log.Printf("handle login: %v", err)
			}
			writeInvalidCredentials(response)
			return
		}
		if err != nil {
			log.Printf("handle login: %v", err)
			http.Error(response, "Anmeldung fehlgeschlagen", http.StatusInternalServerError)
			return
		}

		err = auth.CheckPassword(user.PasswordHash, credentials.Password)
		if err != nil {
			writeInvalidCredentials(response)
			return
		}

		token, err := auth.CreateToken(user.Username)
		if err != nil {
			log.Printf("handle login: %v", err)
			http.Error(response, "Anmeldung fehlgeschlagen", http.StatusInternalServerError)
			return
		}

		response.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(response).Encode(loginResponse{Token: token})
		if err != nil {
			log.Printf("write login response: %v", err)
		}
	}
}

func writeInvalidCredentials(response http.ResponseWriter) {
	http.Error(response, "Benutzername oder Passwort ist falsch", http.StatusUnauthorized)
}
