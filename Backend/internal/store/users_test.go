package store

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestFindUnknownUser(t *testing.T) {
	if os.Getenv("DB_PASSWORD") == "" {
		t.Skip("DB_PASSWORD is not set")
	}

	userStore, err := Open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer userStore.database.Close()

	_, err = userStore.FindUserByUsername(context.Background(), "unknown-test-user")
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("got %v", err)
	}
}
