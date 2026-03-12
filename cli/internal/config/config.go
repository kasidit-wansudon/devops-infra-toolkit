package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// ServiceConfig holds configuration for an individual service.
type ServiceConfig struct {
	Name        string `mapstructure:"name"`
	Image       string `mapstructure:"image"`
	Port        int    `mapstructure:"port"`
	HealthURL   string `mapstructure:"health_url"`
	Host        string `mapstructure:"host"`
	Replicas    int    `mapstructure:"replicas"`
	Environment string `mapstructure:"environment"`
}

// TerraformConfig holds Terraform-related settings.
type TerraformConfig struct {
	WorkDir    string            `mapstructure:"work_dir"`
	Backend    string            `mapstructure:"backend"`
	VarFile    string            `mapstructure:"var_file"`
	Variables  map[string]string `mapstructure:"variables"`
	AutoApprove bool            `mapstructure:"auto_approve"`
}

// DockerRegistryConfig holds Docker registry settings.
type DockerRegistryConfig struct {
	URL      string `mapstructure:"url"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

// SSHHostConfig holds SSH connection settings for a host.
type SSHHostConfig struct {
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	User       string `mapstructure:"user"`
	KeyFile    string `mapstructure:"key_file"`
	Password   string `mapstructure:"password"`
}

// InfraConfig is the top-level configuration struct for infra-cli.
type InfraConfig struct {
	Environment    string                    `mapstructure:"environment"`
	Services       map[string]ServiceConfig  `mapstructure:"services"`
	Terraform      TerraformConfig           `mapstructure:"terraform"`
	DockerRegistry DockerRegistryConfig      `mapstructure:"docker_registry"`
	SSHHosts       map[string]SSHHostConfig  `mapstructure:"ssh_hosts"`
}

// Load reads the configuration from Viper and unmarshals it into InfraConfig.
func Load() (*InfraConfig, error) {
	cfg := &InfraConfig{}
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	return cfg, nil
}

// GetService returns the ServiceConfig for a given service name.
func (c *InfraConfig) GetService(name string) (*ServiceConfig, error) {
	svc, ok := c.Services[name]
	if !ok {
		return nil, fmt.Errorf("service %q not found in configuration", name)
	}
	return &svc, nil
}

// GetSSHHost returns the SSHHostConfig for a given host alias.
func (c *InfraConfig) GetSSHHost(alias string) (*SSHHostConfig, error) {
	host, ok := c.SSHHosts[alias]
	if !ok {
		return nil, fmt.Errorf("SSH host %q not found in configuration", alias)
	}
	return &host, nil
}
