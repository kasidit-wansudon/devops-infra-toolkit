package cmd

import (
	"github.com/spf13/cobra"

	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/docker"
)

var logsCmd = &cobra.Command{
	Use:   "logs <service>",
	Short: "Show the logs of a service",
	Args:  cobra.ExactArgs(1),
	RunE:  runLogs,
}

func init() {
	logsCmd.Flags().BoolP("follow", "f", false, "keep showing new lines")
	logsCmd.Flags().IntP("tail", "n", 100, "number of recent lines to show")
	logsCmd.Flags().String("since", "", "only newer lines, for example 10m or 2026-01-31T00:00:00Z")
	rootCmd.AddCommand(logsCmd)
}

func runLogs(cmd *cobra.Command, args []string) error {
	follow, _ := cmd.Flags().GetBool("follow")
	tail, _ := cmd.Flags().GetInt("tail")
	since, _ := cmd.Flags().GetString("since")

	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	svc, err := cfg.GetService(args[0])
	if err != nil {
		return err
	}
	return docker.NewClient(svc.Host).Logs(cmd.Context(), args[0], tail, since, follow, cmd.OutOrStdout(), cmd.ErrOrStderr())
}
