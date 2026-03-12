package cmd

import (
	"fmt"
	"net/http"
	"time"

	"github.com/spf13/cobra"

	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/config"
)

var healthCmd = &cobra.Command{
	Use:   "health",
	Short: "Check health of services",
	Long:  `Check the health endpoint of one or all configured services.`,
	RunE:  runHealth,
}

func init() {
	healthCmd.Flags().StringP("service", "s", "", "name of the service to check")
	healthCmd.Flags().BoolP("all", "a", false, "check all configured services")
	healthCmd.Flags().DurationP("timeout", "t", 10*time.Second, "HTTP request timeout")

	rootCmd.AddCommand(healthCmd)
}

func runHealth(cmd *cobra.Command, args []string) error {
	service, _ := cmd.Flags().GetString("service")
	all, _ := cmd.Flags().GetBool("all")
	timeout, _ := cmd.Flags().GetDuration("timeout")

	if service == "" && !all {
		return fmt.Errorf("specify --service or --all")
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	client := &http.Client{Timeout: timeout}

	services := make(map[string]config.ServiceConfig)
	if all {
		services = cfg.Services
	} else {
		svc, err := cfg.GetService(service)
		if err != nil {
			return err
		}
		services[service] = *svc
	}

	if len(services) == 0 {
		fmt.Println("No services configured.")
		return nil
	}

	fmt.Printf("%-20s %-10s %s\n", "SERVICE", "STATUS", "DETAILS")
	fmt.Println("------------------------------------------------------")

	for name, svc := range services {
		status, details := checkServiceHealth(client, name, svc)
		fmt.Printf("%-20s %-10s %s\n", name, status, details)
	}

	return nil
}

// checkServiceHealth pings the health URL and returns a status string.
func checkServiceHealth(client *http.Client, name string, svc config.ServiceConfig) (string, string) {
	url := svc.HealthURL
	if url == "" {
		url = fmt.Sprintf("http://%s:%d/health", svc.Host, svc.Port)
	}
	if url == "" {
		return "UNKNOWN", "no health URL configured"
	}

	resp, err := client.Get(url)
	if err != nil {
		return "DOWN", err.Error()
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return "UP", fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	return "UNHEALTHY", fmt.Sprintf("HTTP %d", resp.StatusCode)
}
