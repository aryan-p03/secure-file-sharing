package config

import (
	"github.com/kelseyhightower/envconfig"
)

// Config holds the configuration values for the application
type Config struct {
	ServerPort string `envconfig:"SERVER_PORT"`

	// Database configuration
	PostgresHost     string `envconfig:"POSTGRES_HOST"`
	PostgresPort     string `envconfig:"POSTGRES_PORT"`
	PostgresUser     string `envconfig:"POSTGRES_USER"`
	PostgresPassword string `envconfig:"POSTGRES_PASSWORD"`
	PostgresDB       string `envconfig:"POSTGRES_DB"`
}

// Get loads the configuration from environment variables or from default values
func Get() (*Config, error) {
	cfg := &Config{
		ServerPort:       ":8080",
		PostgresHost:     "localhost",
		PostgresPort:     "5432",
		PostgresUser:     "user",
		PostgresPassword: "pass",
		PostgresDB:       "file_sharing",
	}

	if err := envconfig.Process("", cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
