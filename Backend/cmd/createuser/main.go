package main

import (
	"context"
	"io"
	"log"
	"os"

	"DockDeck/backend/internal/auth"
	"DockDeck/backend/internal/store"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./cmd/createuser <username>, password on stdin")
	}

	password, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	if len(password) == 0 {
		log.Fatal("password must not be empty")
	}

	passwordHash, err := auth.HashPassword(string(password))
	if err != nil {
		log.Fatal(err)
	}

	userStore, err := store.Open(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	err = userStore.CreateUser(context.Background(), os.Args[1], passwordHash)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("user created")
}
