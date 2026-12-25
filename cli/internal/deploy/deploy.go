// Package deploy replaces a running container and puts the old one back if the
// new one does not work.
package deploy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/config"
	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/docker"
	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/health"
)

// Options controls one deployment.
type Options struct {
	Service string
	Config  config.ServiceConfig
	Tag     string
	// Timeout is how long the new container may take to become healthy.
	Timeout time.Duration
	// Interval is the pause between two health checks.
	Interval time.Duration
	Out      io.Writer
}

// Run deploys the service. The port can only be used by one container, so the
// old one is stopped first and the service is away for a moment.
func Run(ctx context.Context, d *docker.Client, o Options) error {
	image := o.Config.Image + ":" + o.Tag
	previous := o.Service + "-previous"
	say := func(format string, args ...any) { _, _ = fmt.Fprintf(o.Out, format+"\n", args...) }

	say("Deploying %s to %s", image, o.Config.HostName())

	if left, err := d.Exists(ctx, previous); err != nil {
		return err
	} else if left {
		return fmt.Errorf("container %s is left from an interrupted deployment; "+
			"look at both, then remove it or rename it back", previous)
	}
	replacing, err := d.Exists(ctx, o.Service)
	if err != nil {
		return err
	}

	// Nothing has been touched if the image does not exist.
	if err := d.Pull(ctx, image); err != nil {
		return err
	}

	// From here on an interruption (Ctrl+C) must not leave the service stopped.
	work := context.WithoutCancel(ctx)
	if replacing {
		if err := d.Stop(work, o.Service); err != nil {
			return err
		}
		if err := d.Rename(work, o.Service, previous); err != nil {
			return errors.Join(err, d.Start(work, o.Service))
		}
	}

	err = d.Run(work, docker.RunOptions{
		Name: o.Service, Image: image, Ports: o.Config.Ports, Env: o.Config.Env, EnvFile: o.Config.EnvFile,
	})
	if err == nil && d.DryRun == nil {
		say("Waiting until it is healthy (at most %s)", o.Timeout)
		err = waitHealthy(ctx, d, o)
	}
	if err != nil {
		if !replacing {
			return fmt.Errorf("%s does not work, the container was left for you to look at: %w", image, err)
		}
		say("It does not work, going back to the previous container")
		if undoErr := rollback(work, d, o.Service, previous); undoErr != nil {
			return fmt.Errorf("deployment failed (%w) AND the previous container could not be restored: %v", err, undoErr)
		}
		return fmt.Errorf("deployment failed, the previous container is running again: %w", err)
	}

	if replacing {
		if err := d.Remove(work, previous); err != nil {
			return fmt.Errorf("%s is running, but the old container could not be removed: %w", image, err)
		}
	}
	if d.DryRun != nil {
		say("Dry run, nothing was changed")
		return nil
	}
	say("%s is running", image)
	return nil
}

func rollback(ctx context.Context, d *docker.Client, name, previous string) error {
	// The new container may not exist at all, so an error here says nothing.
	_ = d.Remove(ctx, name)
	if err := d.Rename(ctx, previous, name); err != nil {
		return err
	}
	return d.Start(ctx, name)
}

func waitHealthy(ctx context.Context, d *docker.Client, o Options) error {
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()

	var last error
	for {
		select {
		case <-ctx.Done():
			return errors.Join(fmt.Errorf("not healthy after %s", o.Timeout), last)
		case <-time.After(o.Interval):
		}

		running, err := d.Running(ctx, o.Service)
		if err != nil {
			last = err
			continue
		}
		if !running {
			return fmt.Errorf("the container has stopped, see: docker logs %s", o.Service)
		}
		if o.Config.HealthURL == "" {
			return nil
		}
		if last = health.Check(ctx, o.Config.HealthURL, 5*time.Second); last == nil {
			return nil
		}
	}
}
