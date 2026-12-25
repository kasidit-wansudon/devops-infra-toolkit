package cmd

import (
	"errors"
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/health"
)

var healthCmd = &cobra.Command{
	Use:   "health [service...]",
	Short: "Check the health URL of some or all services",
	Long:  `Check the health URL of the named services, or of all. Fails if one is not healthy.`,
	RunE:  runHealth,
}

func init() {
	healthCmd.Flags().DurationP("timeout", "t", 10*time.Second, "how long a service may take to answer")
	rootCmd.AddCommand(healthCmd)
}

func runHealth(cmd *cobra.Command, names []string) error {
	timeout, _ := cmd.Flags().GetDuration("timeout")

	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if len(names) == 0 {
		names = cfg.Names()
	}
	if len(names) == 0 {
		return errors.New("no services in the configuration")
	}

	failed := 0
	table := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "SERVICE\tSTATUS\tDETAILS")
	for _, name := range names {
		svc, err := cfg.GetService(name)
		if err != nil {
			return err
		}
		status, details := "UP", svc.HealthURL
		if svc.HealthURL == "" {
			status, details = "UNKNOWN", "no health_url configured"
			failed++
		} else if err := health.Check(cmd.Context(), svc.HealthURL, timeout); err != nil {
			status, details = "DOWN", err.Error()
			failed++
		}
		_, _ = fmt.Fprintf(table, "%s\t%s\t%s\n", name, status, details)
	}
	if err := table.Flush(); err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d services are not healthy", failed, len(names))
	}
	return nil
}
