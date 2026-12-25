package api

import (
	"encoding/json"
	"log"
	"net/http"

	"DockDeck/backend/internal/docker"
	"DockDeck/backend/internal/store"
)

func NewRouter(dockerClient *docker.Client, userStore *store.Store) http.Handler {
	router := http.NewServeMux()
	router.HandleFunc("GET /api/containers", requireToken(handleListContainers(dockerClient)))
	router.HandleFunc("POST /api/login", handleLogin(userStore))

	return router
}

func handleListContainers(dockerClient *docker.Client) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		containers, err := dockerClient.ListContainers(request.Context())
		if err != nil {
			log.Printf("handle list containers: %v", err)
			http.Error(response, "Container konnten nicht geladen werden", http.StatusInternalServerError)
			return
		}

		response.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(response).Encode(containers)
		if err != nil {
			log.Printf("write container list: %v", err)
		}
	}
}
