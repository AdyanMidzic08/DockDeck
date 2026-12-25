package main

import (
	"context"
	"log"
	"net/http"
	"os"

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
	listenAddress := os.Getenv("LISTEN_ADDRESS")
	if listenAddress == "" {
		listenAddress = "127.0.0.1:8080"
	}

	log.Printf("server is listening on %s", listenAddress)
	log.Fatal(http.ListenAndServe(listenAddress, router))
}
