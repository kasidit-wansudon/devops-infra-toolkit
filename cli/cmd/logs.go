package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/config"
	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/docker"
)

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Fetch and stream service logs",
	Long:  `Connect to Docker and retrieve logs for a specified service container.`,
	RunE:  runLogs,
}

func init() {
	logsCmd.Flags().StringP("service", "s", "", "name of the service (required)")
	logsCmd.Flags().BoolP("follow", "f", false, "follow log output")
	logsCmd.Flags().IntP("tail", "n", 100, "number of recent log lines to show")
	logsCmd.Flags().String("since", "", "show logs since timestamp (e.g. 2024-01-01T00:00:00)")

	_ = logsCmd.MarkFlagRequired("service")

	rootCmd.AddCommand(logsCmd)
}

func runLogs(cmd *cobra.Command, args []string) error {
	service, _ := cmd.Flags().GetString("service")
	follow, _ := cmd.Flags().GetBool("follow")
	tail, _ := cmd.Flags().GetInt("tail")
	since, _ := cmd.Flags().GetString("since")

	if service == "" {
		return fmt.Errorf("--service flag is required")
	}

	// Load config to determine Docker host.
	cfg, _ := config.Load()
	dockerHost := ""
	if cfg != nil {
		if svc, err := cfg.GetService(service); err == nil && svc.Host != "" {
			dockerHost = svc.Host
		}
	}

	client := docker.NewClient(dockerHost)

	fmt.Printf("Fetching logs for service %q (tail=%d, follow=%v, since=%q)\n", service, tail, follow, since)
	fmt.Println("---")

	output, err := client.GetLogs(service, tail, follow)
	if err != nil {
		return fmt.Errorf("failed to get logs for %s: %w", service, err)
	}

	fmt.Println(output)
	return nil
}
