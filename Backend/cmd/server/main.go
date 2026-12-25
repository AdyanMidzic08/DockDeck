package main

import (
	"context"
	"log"
	"net/http"

	"DockDeck/backend/internal/api"
	"DockDeck/backend/internal/docker"
	"DockDeck/backend/internal/store"
)

func main() {
	dockerClient, err := docker.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	userStore, err := store.Open(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	router := api.NewRouter(dockerClient, userStore)
	log.Println("server is starting on http://127.0.0.1:8080/api/containers")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", router))
}
