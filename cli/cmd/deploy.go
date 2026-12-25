package cmd

import (
	"time"

	"github.com/spf13/cobra"

	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/deploy"
	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/docker"
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Replace a container with a new version",
	Long: `Pull the image, replace the running container and wait until the new one is
healthy. If it does not get healthy, the previous container is started again and
the command fails.`,
	Args: cobra.NoArgs,
	RunE: runDeploy,
}

func init() {
	deployCmd.Flags().StringP("service", "s", "", "service from the configuration (required)")
	deployCmd.Flags().StringP("tag", "t", "", "image tag to deploy (required)")
	deployCmd.Flags().Duration("timeout", time.Minute, "how long the service may take to become healthy")
	deployCmd.Flags().Bool("dry-run", false, "print the docker commands instead of running them")
	_ = deployCmd.MarkFlagRequired("service")
	_ = deployCmd.MarkFlagRequired("tag")

	rootCmd.AddCommand(deployCmd)
}

func runDeploy(cmd *cobra.Command, _ []string) error {
	service, _ := cmd.Flags().GetString("service")
	tag, _ := cmd.Flags().GetString("tag")
	timeout, _ := cmd.Flags().GetDuration("timeout")
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	svc, err := cfg.GetService(service)
	if err != nil {
		return err
	}

	client := docker.NewClient(svc.Host)
	if dryRun {
		client.DryRun = cmd.OutOrStdout()
	}
	return deploy.Run(cmd.Context(), client, deploy.Options{
		Service: service, Config: *svc, Tag: tag,
		Timeout: timeout, Interval: 2 * time.Second, Out: cmd.OutOrStdout(),
	})
}
