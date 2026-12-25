package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/kasidit-wansudon/devops-infra-toolkit/cli/internal/config"
)

var cfgFile string

// rootCmd is the top-level command for infra-cli.
var rootCmd = &cobra.Command{
	Use:   "infra-cli",
	Short: "Run containers on a few Docker hosts",
	Long: `infra-cli deploys containers to Docker hosts, checks their health, shows
their logs, runs database migrations, keeps encrypted secrets and creates new
projects from templates.`,
	SilenceUsage: true,
}

// Execute runs the root command.
func Execute(version string) {
	rootCmd.Version = version

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "",
		"config file (default: .infra-cli.yaml here or in the home directory); use one per environment")
}

func loadConfig() (*config.InfraConfig, error) {
	return config.Load(cfgFile)
}
