package deploy

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/config"
	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/docker"
)

// fakeDocker stands in for the docker command. Containers are files; the content
// is "<image> <running|stopped>". Images with the tag "crash" stop at once and
// the tag "missing" does not exist.
const fakeDocker = `#!/bin/sh
set -e
echo "$*" >> "$FAKE/commands"
[ "$1" = "-H" ] && shift 2
cmd=$1; shift
case $cmd in
  pull) case $1 in *:missing) echo "manifest unknown" >&2; exit 1;; esac ;;
  ps) name=$(echo "$3" | sed 's/^name=^.\(.*\)\$$/\1/'); [ -f "$FAKE/c-$name" ] && echo "$name"; true ;;
  stop) echo "$(cut -d' ' -f1 "$FAKE/c-$1") stopped" > "$FAKE/c-$1" ;;
  start) echo "$(cut -d' ' -f1 "$FAKE/c-$1") running" > "$FAKE/c-$1" ;;
  rename) mv "$FAKE/c-$1" "$FAKE/c-$2" ;;
  rm) rm "$FAKE/c-$2" ;;
  run)
    while [ $# -gt 1 ]; do [ "$1" = "--name" ] && name=$2; shift; done
    case $1 in *:crash) state=stopped;; *) state=running;; esac
    echo "$1 $state" > "$FAKE/c-$name" ;;
  inspect) grep -q running "$FAKE/c-$3" && echo "true 0" || echo "false 0" ;;
  *) echo "unexpected command $cmd" >&2; exit 1 ;;
esac
`

type world struct {
	t   *testing.T
	dir string
}

func setup(t *testing.T) world {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(fakeDocker), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE", dir)
	return world{t, dir}
}

func (w world) read(name string) string {
	b, _ := os.ReadFile(filepath.Join(w.dir, name))
	return strings.TrimSpace(string(b))
}

func (w world) deploy(tag, healthURL string, dryRun bool) (string, error) {
	var out bytes.Buffer
	client := docker.NewClient("ssh://deploy@server1")
	if dryRun {
		client.DryRun = &out
	}
	err := Run(context.Background(), client, Options{
		Service: "api", Tag: tag,
		Config: config.ServiceConfig{
			Image: "example/api", Host: "ssh://deploy@server1", Ports: []string{"8080:8080"},
			Env: []string{"MODE=x"}, EnvFile: "api.env", HealthURL: healthURL,
		},
		Timeout: 150 * time.Millisecond, Interval: 10 * time.Millisecond, Out: &out,
	})
	return out.String(), err
}

func (w world) want(name, content string) {
	w.t.Helper()
	if got := w.read(name); got != content {
		w.t.Errorf("%s is %q, want %q\ncommands:\n%s", name, got, content, w.read("commands"))
	}
}

func healthServer(t *testing.T, status int) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, "hello")
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestFirstDeploymentAndUpdate(t *testing.T) {
	w := setup(t)
	url := healthServer(t, http.StatusOK)
	for _, tag := range []string{"v1", "v2"} {
		if out, err := w.deploy(tag, url, false); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		w.want("c-api", "example/api:"+tag+" running")
		w.want("c-api-previous", "")
	}
	run := "-H ssh://deploy@server1 run --detach --name api --restart unless-stopped " +
		"--publish 8080:8080 --env-file api.env --env MODE=x example/api:v2"
	if !strings.Contains(w.read("commands"), run) {
		t.Errorf("missing %q in\n%s", run, w.read("commands"))
	}
}

func TestBrokenVersionsAreRolledBack(t *testing.T) {
	for name, tc := range map[string]struct {
		tag    string
		status int
	}{
		"container stops":     {"crash", http.StatusOK},
		"service answers 500": {"v2", http.StatusInternalServerError},
		"image is missing":    {"missing", http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			w := setup(t)
			if _, err := w.deploy("v1", "", false); err != nil {
				t.Fatal(err)
			}
			if _, err := w.deploy(tc.tag, healthServer(t, tc.status), false); err == nil {
				t.Fatal("a failed deployment must be reported")
			}
			w.want("c-api", "example/api:v1 running")
			w.want("c-api-previous", "")
		})
	}
}

func TestLeftoverOfAnInterruptedDeploymentIsNotTouched(t *testing.T) {
	w := setup(t)
	if err := os.WriteFile(filepath.Join(w.dir, "c-api-previous"), []byte("example/api:v0 stopped"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := w.deploy("v1", "", false); err == nil {
		t.Fatal("expected an error")
	}
	w.want("c-api-previous", "example/api:v0 stopped")
	w.want("c-api", "")
}

func TestDryRunChangesNothing(t *testing.T) {
	w := setup(t)
	if _, err := w.deploy("v1", "", false); err != nil {
		t.Fatal(err)
	}
	out, err := w.deploy("v2", "", true)
	if err != nil {
		t.Fatal(err)
	}
	w.want("c-api", "example/api:v1 running")
	for _, step := range []string{"pull example/api:v2", "stop api", "rename api api-previous", "rm --force api-previous"} {
		if !strings.Contains(out, step) {
			t.Errorf("dry run does not show %q:\n%s", step, out)
		}
	}
}
