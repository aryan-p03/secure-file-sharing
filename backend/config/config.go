package config

import (
	"github.com/kelseyhightower/envconfig"
)

// Config holds the configuration values for the application
type Config struct {
	ServerPort string `envconfig:"SERVER_PORT"`
}

var cfg *Config

// Get loads the configuration from environment variables or from default values
func Get() (*Config, error) {
	if cfg != nil {
		return cfg, nil
	}

	cfg = &Config{
		ServerPort: ":8080",
	}
	if err := envconfig.Process("", cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
