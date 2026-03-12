package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Scaffold a new project from a template",
	Long: `Generate a new project directory structure from a built-in
template. Supported templates: microservice, api.`,
	RunE: runInit,
}

func init() {
	initCmd.Flags().StringP("template", "t", "microservice", "project template (microservice or api)")
	initCmd.Flags().StringP("name", "n", "", "project name (required)")
	initCmd.Flags().StringP("output", "o", ".", "output directory")

	_ = initCmd.MarkFlagRequired("name")

	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	tmpl, _ := cmd.Flags().GetString("template")
	name, _ := cmd.Flags().GetString("name")
	output, _ := cmd.Flags().GetString("output")

	if tmpl != "microservice" && tmpl != "api" {
		return fmt.Errorf("unsupported template %q; use 'microservice' or 'api'", tmpl)
	}
	if name == "" {
		return fmt.Errorf("--name is required")
	}

	projectDir := filepath.Join(output, name)
	fmt.Printf("Scaffolding %q project %q in %s\n", tmpl, name, projectDir)

	switch tmpl {
	case "microservice":
		return scaffoldMicroservice(projectDir, name)
	case "api":
		return scaffoldAPI(projectDir, name)
	default:
		return fmt.Errorf("unknown template: %s", tmpl)
	}
}

func scaffoldMicroservice(dir, name string) error {
	dirs := []string{
		filepath.Join(dir, "cmd", name),
		filepath.Join(dir, "internal", "handler"),
		filepath.Join(dir, "internal", "service"),
		filepath.Join(dir, "internal", "repository"),
		filepath.Join(dir, "configs"),
		filepath.Join(dir, "deployments"),
		filepath.Join(dir, "migrations"),
	}

	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", d, err)
		}
	}

	files := map[string]string{
		filepath.Join(dir, "cmd", name, "main.go"): fmt.Sprintf(
			"package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Starting %s service...\")\n}\n", name),
		filepath.Join(dir, "Dockerfile"): fmt.Sprintf(
			"FROM golang:1.22-alpine AS builder\nWORKDIR /app\nCOPY . .\nRUN go build -o /%s ./cmd/%s\n\nFROM alpine:3.19\nCOPY --from=builder /%s /%s\nENTRYPOINT [\"/%s\"]\n", name, name, name, name, name),
		filepath.Join(dir, "configs", "config.yaml"):     fmt.Sprintf("service:\n  name: %s\n  port: 8080\n", name),
		filepath.Join(dir, "deployments", "docker-compose.yaml"): fmt.Sprintf("version: \"3.8\"\nservices:\n  %s:\n    build: .\n    ports:\n      - \"8080:8080\"\n", name),
	}

	return writeFiles(files)
}

func scaffoldAPI(dir, name string) error {
	dirs := []string{
		filepath.Join(dir, "cmd", name),
		filepath.Join(dir, "internal", "api"),
		filepath.Join(dir, "internal", "middleware"),
		filepath.Join(dir, "internal", "models"),
		filepath.Join(dir, "configs"),
	}

	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", d, err)
		}
	}

	files := map[string]string{
		filepath.Join(dir, "cmd", name, "main.go"): fmt.Sprintf(
			"package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Starting %s API server...\")\n}\n", name),
		filepath.Join(dir, "Dockerfile"): fmt.Sprintf(
			"FROM golang:1.22-alpine AS builder\nWORKDIR /app\nCOPY . .\nRUN go build -o /%s ./cmd/%s\n\nFROM alpine:3.19\nCOPY --from=builder /%s /%s\nENTRYPOINT [\"/%s\"]\n", name, name, name, name, name),
		filepath.Join(dir, "configs", "config.yaml"): fmt.Sprintf("api:\n  name: %s\n  port: 8080\n  version: v1\n", name),
	}

	return writeFiles(files)
}

// writeFiles creates files with the given content map.
func writeFiles(files map[string]string) error {
	for path, content := range files {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory for %s: %w", path, err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", path, err)
		}
		fmt.Printf("  Created: %s\n", path)
	}
	return nil
}
