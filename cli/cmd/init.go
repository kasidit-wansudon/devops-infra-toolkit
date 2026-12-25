package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/scaffold"
)

var initCmd = &cobra.Command{
	Use:   "init <name>",
	Short: "Create a new Go project from a template",
	Args:  cobra.ExactArgs(1),
	RunE:  runInit,
}

func init() {
	initCmd.Flags().StringP("template", "t", "microservice", "one of: "+strings.Join(scaffold.Names(), ", "))
	initCmd.Flags().StringP("output", "o", ".", "directory in which the project directory is created")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	template, _ := cmd.Flags().GetString("template")
	output, _ := cmd.Flags().GetString("output")

	dir := filepath.Join(output, args[0])
	files, err := scaffold.Create(template, args[0], dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "created", f)
	}
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "\nNext: cd %s && cp .env.example .env && make docker-run\n", dir)
	return nil
}
