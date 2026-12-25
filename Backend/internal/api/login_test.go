package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"DockDeck/backend/internal/auth"
	"DockDeck/backend/internal/store"
)

type fakeUsers struct {
	user store.User
	err  error
}

func (fake fakeUsers) FindUserByUsername(ctx context.Context, username string) (store.User, error) {
	return fake.user, fake.err
}

func TestLogin(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-key-with-at-least-32-bytes")

	passwordHash, err := auth.HashPassword("correct password")
	if err != nil {
		t.Fatal(err)
	}
	knownUser := fakeUsers{user: store.User{Username: "adyan", PasswordHash: passwordHash}}
	unknownUser := fakeUsers{err: store.ErrUserNotFound}
	brokenDatabase := fakeUsers{err: errors.New("secret detail")}

	testCases := []struct {
		name               string
		users              fakeUsers
		body               string
		expectedStatusCode int
	}{
		{"correct password", knownUser, `{"username":"adyan","password":"correct password"}`, http.StatusOK},
		{"wrong password", knownUser, `{"username":"adyan","password":"wrong"}`, http.StatusUnauthorized},
		{"unknown user", unknownUser, `{"username":"nobody","password":"wrong"}`, http.StatusUnauthorized},
		{"database error", brokenDatabase, `{"username":"adyan","password":"wrong"}`, http.StatusInternalServerError},
		{"invalid body", knownUser, `not json`, http.StatusBadRequest},
	}

	for _, testCase := range testCases {
		responseRecorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(testCase.body))
		handleLogin(testCase.users).ServeHTTP(responseRecorder, request)

		if responseRecorder.Code != testCase.expectedStatusCode {
			t.Errorf("%s: got %d", testCase.name, responseRecorder.Code)
		}
		if strings.Contains(responseRecorder.Body.String(), "secret detail") {
			t.Errorf("%s: database error is exposed to the user", testCase.name)
		}
	}
}
