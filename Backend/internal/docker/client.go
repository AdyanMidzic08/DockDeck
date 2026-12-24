package docker

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/moby/moby/client"
)

type Container struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Image  string `json:"image"`
	State  string `json:"state"`
	Status string `json:"status"`
}

type Client struct {
	dockerClient *client.Client
}

func NewClient() (*Client, error) {
	clientOptions := []client.Opt{client.FromEnv}
	if os.Getenv(client.EnvOverrideHost) == "" {
		dockerHost := findDockerHost()
		if dockerHost != "" {
			clientOptions = append(clientOptions, client.WithHost(dockerHost))
		}
	}

	dockerClient, err := client.New(clientOptions...)
	if err != nil {
		return nil, fmt.Errorf("create docker client: %w", err)
	}

	return &Client{dockerClient: dockerClient}, nil
}

func findDockerHost() string {
	contextCommand := exec.Command("docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
	commandOutput, err := contextCommand.Output()
	if err != nil {
		// Without the Docker CLI, for example inside a container, the default socket is used.
		return ""
	}

	return strings.TrimSpace(string(commandOutput))
}

func (dockerService *Client) ListContainers(ctx context.Context) ([]Container, error) {
	containerListOptions := client.ContainerListOptions{All: true}
	containerListResult, err := dockerService.dockerClient.ContainerList(ctx, containerListOptions)
	if err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}

	containers := []Container{}
	for _, containerSummary := range containerListResult.Items {
		containerName := ""
		if len(containerSummary.Names) > 0 {
			containerName = strings.TrimPrefix(containerSummary.Names[0], "/")
		}

		containers = append(containers, Container{
			ID:     containerSummary.ID,
			Name:   containerName,
			Image:  containerSummary.Image,
			State:  string(containerSummary.State),
			Status: containerSummary.Status,
		})
	}

	return containers, nil
}
