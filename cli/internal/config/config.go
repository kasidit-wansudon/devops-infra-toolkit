// Package config reads the infra-cli configuration file.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/spf13/viper"
)

// ServiceConfig describes one container.
type ServiceConfig struct {
	// Image without a tag, for example ghcr.io/you/api.
	Image string `mapstructure:"image"`
	// Host is the Docker host, for example ssh://deploy@server1. Empty means the
	// local Docker.
	Host string `mapstructure:"host"`
	// Ports as in "docker run -p", for example "8080:8080".
	Ports []string `mapstructure:"ports"`
	// Env as "NAME=value". Keep secrets in EnvFile.
	Env     []string `mapstructure:"env"`
	EnvFile string   `mapstructure:"env_file"`
	// HealthURL has to answer with 2xx once the service is up.
	HealthURL string `mapstructure:"health_url"`
}

// InfraConfig is the top-level configuration struct for infra-cli.
type InfraConfig struct {
	Services map[string]ServiceConfig `mapstructure:"services"`
}

// Load reads the given file, or .infra-cli.yaml from the current or the home
// directory. Unknown settings are an error, so that a typo does not go unnoticed.
func Load(file string) (*InfraConfig, error) {
	v := viper.New()
	if file != "" {
		v.SetConfigFile(file)
	} else {
		v.AddConfigPath(".")
		if home, err := os.UserHomeDir(); err == nil {
			v.AddConfigPath(home)
		}
		v.SetConfigType("yaml")
		v.SetConfigName(".infra-cli")
	}

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) {
			return nil, errors.New("no .infra-cli.yaml found here or in the home directory; name one with --config")
		}
		return nil, fmt.Errorf("read config: %w", err)
	}
	cfg := &InfraConfig{}
	if err := v.UnmarshalExact(cfg); err != nil {
		return nil, fmt.Errorf("read config %s: %w", v.ConfigFileUsed(), err)
	}
	for name, svc := range cfg.Services {
		if svc.Image == "" {
			return nil, fmt.Errorf("service %q has no image", name)
		}
	}
	return cfg, nil
}

// GetService returns the ServiceConfig for a given service name.
func (c *InfraConfig) GetService(name string) (*ServiceConfig, error) {
	svc, ok := c.Services[strings.ToLower(name)] // viper stores keys in lower case
	if !ok {
		return nil, fmt.Errorf("service %q is not in the configuration (known: %s)", name, strings.Join(c.Names(), ", "))
	}
	return &svc, nil
}

// Names returns all service names in alphabetical order.
func (c *InfraConfig) Names() []string {
	names := make([]string, 0, len(c.Services))
	for name := range c.Services {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// HostName returns the name of the machine the service runs on.
func (s *ServiceConfig) HostName() string {
	if s.Host == "" {
		return "localhost"
	}
	if u, err := url.Parse(s.Host); err == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	return s.Host
}
