package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTemplatesMakeWorkingProjects(t *testing.T) {
	for _, template := range Names() {
		t.Run(template, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "demo-app")
			files, err := Create(template, "demo-app", dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range files {
				content, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(content), placeholder) || strings.HasSuffix(f, ".tmpl") {
					t.Errorf("%s was not filled in", f)
				}
			}
			for _, want := range []string{"go.mod", "main.go", "Dockerfile", "docker-compose.yml", ".env.example", ".gitignore"} {
				if _, err := os.Stat(filepath.Join(dir, want)); err != nil {
					t.Error(err)
				}
			}
			if testing.Short() {
				return
			}
			for _, args := range [][]string{{"vet", "./..."}, {"test", "./..."}} {
				cmd := exec.Command("go", args...)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Errorf("go %v: %v\n%s", args, err, out)
				}
			}
		})
	}
}

func TestCreateRefuses(t *testing.T) {
	parent := t.TempDir()
	if _, err := Create("api", "taken", parent); err == nil {
		t.Error("an existing directory was accepted")
	}
	for _, name := range []string{"", "../escape", "With Space", "Upper"} {
		if _, err := Create("api", name, filepath.Join(parent, "x")); err == nil {
			t.Errorf("name %q was accepted", name)
		}
	}
	if _, err := Create("nope", "app", filepath.Join(parent, "x")); err == nil {
		t.Error("an unknown template was accepted")
	}
}
