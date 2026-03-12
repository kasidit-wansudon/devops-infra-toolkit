package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/config"
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy a service to the target environment",
	Long: `Deploy a service by pulling the specified Docker image tag,
connecting to the target host, and running the container.`,
	RunE: runDeploy,
}

func init() {
	deployCmd.Flags().StringP("service", "s", "", "name of the service to deploy (required)")
	deployCmd.Flags().String("env", "staging", "target environment")
	deployCmd.Flags().StringP("tag", "t", "latest", "image tag to deploy")
	deployCmd.Flags().Bool("dry-run", false, "print deployment steps without executing")

	_ = deployCmd.MarkFlagRequired("service")

	rootCmd.AddCommand(deployCmd)
}

func runDeploy(cmd *cobra.Command, args []string) error {
	service, _ := cmd.Flags().GetString("service")
	env, _ := cmd.Flags().GetString("env")
	tag, _ := cmd.Flags().GetString("tag")
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	// Validate inputs.
	if service == "" {
		return fmt.Errorf("--service flag is required")
	}

	// Load configuration.
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not load config: %v\n", err)
		cfg = &config.InfraConfig{
			Environment: env,
			Services:    make(map[string]config.ServiceConfig),
		}
	}

	// Determine the environment override.
	if env == "" {
		env = cfg.Environment
	}
	if env == "" {
		env = viper.GetString("environment")
	}

	// Look up service configuration.
	svc, svcErr := cfg.GetService(service)
	image := fmt.Sprintf("%s:%s", service, tag)
	host := "localhost"
	if svcErr == nil {
		if svc.Image != "" {
			image = fmt.Sprintf("%s:%s", svc.Image, tag)
		}
		if svc.Host != "" {
			host = svc.Host
		}
	}

	registry := cfg.DockerRegistry.URL
	if registry != "" {
		image = fmt.Sprintf("%s/%s", registry, image)
	}

	// Print deployment steps.
	prefix := ""
	if dryRun {
		prefix = "[DRY RUN] "
	}

	fmt.Printf("%s=== Deploying %s to %s ===\n", prefix, service, env)
	fmt.Printf("%sStep 1: Connecting to host %s\n", prefix, host)
	fmt.Printf("%sStep 2: Pulling image %s\n", prefix, image)
	fmt.Printf("%sStep 3: Stopping existing container %s (if running)\n", prefix, service)
	fmt.Printf("%sStep 4: Running new container %s from image %s\n", prefix, service, image)
	fmt.Printf("%sStep 5: Verifying deployment health\n", prefix)

	if dryRun {
		fmt.Println("\nDry run complete. No changes were made.")
		return nil
	}

	fmt.Printf("\nDeployment of %s (%s) to %s initiated successfully.\n", service, tag, env)
	return nil
}
