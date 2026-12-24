package docker

import (
	"testing"

	"github.com/moby/moby/client"
)

func TestNewClientWithoutDockerCommand(t *testing.T) {
	t.Setenv("DOCKER_HOST", "")
	t.Setenv("PATH", "")

	dockerClient, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}
	if dockerClient.dockerClient.DaemonHost() != client.DefaultDockerHost {
		t.Fatalf("got host %s", dockerClient.dockerClient.DaemonHost())
	}
}
