// Package scaffold creates new projects from the built-in templates.
package scaffold

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Go files and module files end in .tmpl, otherwise they would be compiled as a
// part of this module. "all:" includes files that start with a dot.
//
//go:embed all:templates
var templates embed.FS

// placeholder is replaced by the project name everywhere in a template.
const placeholder = "__NAME__"

var validName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)

// Names returns the available templates.
func Names() []string {
	entries, err := templates.ReadDir("templates")
	if err != nil {
		panic(err) // embedded at build time
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// Create writes a new project to dir and returns the files it made. The
// directory must not exist, so that nothing is ever overwritten.
func Create(template, name, dir string) ([]string, error) {
	if !validName.MatchString(name) {
		return nil, fmt.Errorf("%q is not a usable name: lower-case letters, digits and hyphens, starting with a letter", name)
	}
	root, err := fs.Sub(templates, "templates/"+template)
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(root, "."); err != nil {
		return nil, fmt.Errorf("unknown template %q, there are: %s", template, strings.Join(Names(), ", "))
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return nil, err
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return nil, err
	}

	var created []string
	err = fs.WalkDir(root, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return err
		}
		target := filepath.Join(dir, strings.TrimSuffix(filepath.FromSlash(path), ".tmpl"))
		if entry.IsDir() {
			return os.Mkdir(target, 0o755)
		}
		content, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		created = append(created, target)
		return os.WriteFile(target, []byte(strings.ReplaceAll(string(content), placeholder, name)), 0o644)
	})
	return created, err
}
