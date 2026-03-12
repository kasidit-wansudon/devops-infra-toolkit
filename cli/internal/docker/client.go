package docker

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Client wraps Docker CLI operations.
type Client struct {
	Host string
}

// NewClient creates a new Docker client. If host is empty, the local Docker
// daemon is used.
func NewClient(host string) *Client {
	return &Client{Host: host}
}

// buildCmd creates an exec.Cmd for the docker CLI with optional host override.
func (c *Client) buildCmd(args ...string) *exec.Cmd {
	if c.Host != "" {
		args = append([]string{"-H", c.Host}, args...)
	}
	return exec.Command("docker", args...)
}

// run executes a docker command and returns combined stdout/stderr.
func (c *Client) run(args ...string) (string, error) {
	cmd := c.buildCmd(args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("docker %s failed: %w\nstderr: %s", strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(stdout.String()), nil
}

// PullImage pulls a Docker image by its reference (e.g. "nginx:latest").
func (c *Client) PullImage(image string) error {
	_, err := c.run("pull", image)
	return err
}

// RunContainer starts a new container with the given parameters.
func (c *Client) RunContainer(name, image string, ports []string, envVars []string, detach bool) (string, error) {
	args := []string{"run"}
	if detach {
		args = append(args, "-d")
	}
	if name != "" {
		args = append(args, "--name", name)
	}
	for _, p := range ports {
		args = append(args, "-p", p)
	}
	for _, e := range envVars {
		args = append(args, "-e", e)
	}
	args = append(args, image)
	return c.run(args...)
}

// StopContainer stops a running container by name or ID.
func (c *Client) StopContainer(nameOrID string) error {
	_, err := c.run("stop", nameOrID)
	return err
}

// GetLogs retrieves the logs from a container. If tail > 0, only the last
// tail lines are returned. If follow is true, the command will stream logs.
func (c *Client) GetLogs(nameOrID string, tail int, follow bool) (string, error) {
	args := []string{"logs"}
	if follow {
		args = append(args, "--follow")
	}
	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}
	args = append(args, nameOrID)
	return c.run(args...)
}

// ListContainers returns the output of docker ps. If all is true, stopped
// containers are included.
func (c *Client) ListContainers(all bool) (string, error) {
	args := []string{"ps"}
	if all {
		args = append(args, "-a")
	}
	return c.run(args...)
}
