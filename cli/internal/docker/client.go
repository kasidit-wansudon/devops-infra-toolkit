// Package docker drives the docker command line tool. Remote hosts are reached
// through Docker's own SSH support, so ~/.ssh/config, keys and known_hosts apply.
package docker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// Client runs docker commands against one host.
type Client struct {
	host string
	// DryRun, if set, gets the commands that change something instead of Docker.
	DryRun io.Writer
}

// NewClient creates a client. An empty host means the local Docker.
func NewClient(host string) *Client {
	return &Client{host: host}
}

func (c *Client) args(args []string) []string {
	if c.host != "" {
		return append([]string{"-H", c.host}, args...)
	}
	return args
}

func (c *Client) output(ctx context.Context, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "docker", c.args(args)...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("docker %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

func (c *Client) change(ctx context.Context, args ...string) error {
	if c.DryRun != nil {
		_, err := fmt.Fprintln(c.DryRun, "docker", strings.Join(c.args(args), " "))
		return err
	}
	_, err := c.output(ctx, args...)
	return err
}

// Pull downloads an image.
func (c *Client) Pull(ctx context.Context, image string) error { return c.change(ctx, "pull", image) }

// Stop stops a running container.
func (c *Client) Stop(ctx context.Context, name string) error { return c.change(ctx, "stop", name) }

// Start starts a stopped container.
func (c *Client) Start(ctx context.Context, name string) error { return c.change(ctx, "start", name) }

// Remove deletes a container, running or not. Its volumes are kept.
func (c *Client) Remove(ctx context.Context, name string) error {
	return c.change(ctx, "rm", "--force", name)
}

// Rename gives a container another name.
func (c *Client) Rename(ctx context.Context, from, to string) error {
	return c.change(ctx, "rename", from, to)
}

// RunOptions describes a new container.
type RunOptions struct {
	Name, Image string
	Ports, Env  []string
	EnvFile     string
}

// Run starts a container in the background that comes back after a reboot.
func (c *Client) Run(ctx context.Context, o RunOptions) error {
	args := []string{"run", "--detach", "--name", o.Name, "--restart", "unless-stopped"}
	for _, p := range o.Ports {
		args = append(args, "--publish", p)
	}
	if o.EnvFile != "" {
		args = append(args, "--env-file", o.EnvFile)
	}
	for _, e := range o.Env {
		args = append(args, "--env", e)
	}
	return c.change(ctx, append(args, o.Image)...)
}

// Exists reports whether there is a container with exactly this name.
func (c *Client) Exists(ctx context.Context, name string) (bool, error) {
	out, err := c.output(ctx, "ps", "--all", "--filter", "name=^/"+name+"$", "--format", "{{.Names}}")
	return out == name, err
}

// Running reports whether the container is running and has not been restarted.
func (c *Client) Running(ctx context.Context, name string) (bool, error) {
	out, err := c.output(ctx, "inspect", "--format", "{{.State.Running}} {{.RestartCount}}", name)
	return out == "true 0", err
}

// Logs copies the logs of a container to the writers until it ends, or, with
// follow, until ctx does.
func (c *Client) Logs(ctx context.Context, name string, tail int, since string, follow bool, stdout, stderr io.Writer) error {
	args := []string{"logs", "--tail", fmt.Sprint(tail)}
	if since != "" {
		args = append(args, "--since", since)
	}
	if follow {
		args = append(args, "--follow")
	}
	cmd := exec.CommandContext(ctx, "docker", c.args(append(args, name))...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Run(); err != nil && ctx.Err() == nil {
		return fmt.Errorf("docker logs: %w", err)
	}
	return nil
}
