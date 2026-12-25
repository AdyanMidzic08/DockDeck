package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"DockDeck/backend/internal/auth"
	"DockDeck/backend/internal/docker"
)

func requestContainerList(t *testing.T, dockerStatusCode int, dockerResponseBody string) *httptest.ResponseRecorder {
	t.Helper()

	fakeDockerServer := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if !strings.HasSuffix(request.URL.Path, "/containers/json") {
			return
		}
		if request.URL.Query().Get("all") != "1" {
			t.Error("stopped containers are not requested")
		}
		response.Header().Set("Content-Type", "application/json")
		response.WriteHeader(dockerStatusCode)
		response.Write([]byte(dockerResponseBody))
	}))
	t.Cleanup(fakeDockerServer.Close)

	t.Setenv("DOCKER_HOST", strings.Replace(fakeDockerServer.URL, "http://", "tcp://", 1))
	t.Setenv("DOCKER_API_VERSION", "1.54")
	t.Setenv("DOCKER_CERT_PATH", "")

	t.Setenv("JWT_SECRET", "test-secret-key-with-at-least-32-bytes")
	tokenString, err := auth.CreateToken("adyan")
	if err != nil {
		t.Fatal(err)
	}

	dockerClient, err := docker.NewClient()
	if err != nil {
		t.Fatal(err)
	}

	responseRecorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/containers", nil)
	request.Header.Set("Authorization", "Bearer "+tokenString)
	NewRouter(dockerClient, nil).ServeHTTP(responseRecorder, request)

	return responseRecorder
}

func TestListContainers(t *testing.T) {
	dockerResponseBody := `[
		{"Id":"abc","Names":["/web"],"Image":"nginx","State":"exited","Status":"Exited (0)"},
		{"Id":"def","Names":[],"Image":"mysql","State":"dead","Status":"Dead"}
	]`
	expectedBody := `[{"id":"abc","name":"web","image":"nginx","state":"exited","status":"Exited (0)"},` +
		`{"id":"def","name":"","image":"mysql","state":"dead","status":"Dead"}]`

	responseRecorder := requestContainerList(t, http.StatusOK, dockerResponseBody)
	responseBody := strings.TrimSpace(responseRecorder.Body.String())

	if responseRecorder.Code != http.StatusOK || responseBody != expectedBody {
		t.Fatalf("got %d %s", responseRecorder.Code, responseBody)
	}
}

func TestListContainersWithDockerError(t *testing.T) {
	responseRecorder := requestContainerList(t, http.StatusInternalServerError, `{"message":"secret detail"}`)

	if responseRecorder.Code != http.StatusInternalServerError {
		t.Fatalf("got %d", responseRecorder.Code)
	}
	if strings.Contains(responseRecorder.Body.String(), "secret detail") {
		t.Fatal("docker error is exposed to the user")
	}
}

func TestListContainersWithoutValidToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-key-with-at-least-32-bytes")

	for _, authorizationHeader := range []string{"", "Bearer invalid", "invalid"} {
		responseRecorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/api/containers", nil)
		request.Header.Set("Authorization", authorizationHeader)
		NewRouter(nil, nil).ServeHTTP(responseRecorder, request)

		if responseRecorder.Code != http.StatusUnauthorized {
			t.Errorf("header %q: got %d", authorizationHeader, responseRecorder.Code)
		}
	}
}
