package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile     string
	verbose     bool
	environment string
)

// rootCmd is the top-level command for infra-cli.
var rootCmd = &cobra.Command{
	Use:   "infra-cli",
	Short: "Infrastructure management CLI toolkit",
	Long: `infra-cli is a comprehensive infrastructure management tool
that provides commands for deploying services, checking health,
streaming logs, running database migrations, managing secrets,
and scaffolding new projects.`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is .infra-cli.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")
	rootCmd.PersistentFlags().StringVarP(&environment, "environment", "e", "staging", "target environment")

	_ = viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	_ = viper.BindPFlag("environment", rootCmd.PersistentFlags().Lookup("environment"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Warning: unable to find home directory:", err)
		}

		// Search for config in current directory, then home directory.
		viper.AddConfigPath(".")
		if home != "" {
			viper.AddConfigPath(home)
		}
		viper.SetConfigType("yaml")
		viper.SetConfigName(".infra-cli")
	}

	viper.SetEnvPrefix("INFRA")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		if verbose {
			fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
		}
	}
}
