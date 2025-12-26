package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
)

// config holds the configuration values for the application
type config struct {
	ServerPort     string `envconfig:"SERVER_PORT"`
	IsProduction   bool   `envconfig:"IS_PRODUCTION"`
	DatabaseConfig databaseConfig
	MinioConfig    minioConfig
	JWTConfig      jwtConfig
	Argon2idConfig argon2idConfig
}

// databaseConfig holds the database configuration values
type databaseConfig struct {
	Host     string `envconfig:"POSTGRES_HOST"`
	Port     string `envconfig:"POSTGRES_PORT"`
	User     string `envconfig:"POSTGRES_USER"`
	Password string `envconfig:"POSTGRES_PASSWORD"`
	DBName   string `envconfig:"POSTGRES_DB"`
}

// minioConfig holds the Minio object storage configuration values
type minioConfig struct {
	Endpoint        string            `envconfig:"MINIO_ENDPOINT"`
	AccessKeyID     string            `envconfig:"MINIO_ACCESS_KEY_ID"`
	SecretAccessKey string            `envconfig:"MINIO_SECRET_ACCESS_KEY"`
	UseSSL          bool              `envconfig:"MINIO_USE_SSL"`
	Buckets         map[string]string `envconfig:"MINIO_BUCKETS"`
}

// jwtConfig holds the JWT configuration values
type jwtConfig struct {
	SecretKey            string        `envconfig:"JWT_SECRET_KEY"`
	AccessTokenDuration  time.Duration `envconfig:"JWT_ACCESS_TOKEN_DURATION"`
	RefreshTokenDuration time.Duration `envconfig:"JWT_REFRESH_TOKEN_DURATION"`
}

// argon2idConfig holds the Argon2id configuration values
type argon2idConfig struct {
	Time    uint32 `envconfig:"ARGON2ID_TIME"`
	Memory  uint32 `envconfig:"ARGON2ID_MEMORY"`
	Threads uint8  `envconfig:"ARGON2ID_THREADS"`
	KeyLen  uint32 `envconfig:"ARGON2ID_KEY_LEN"`
	SaltLen uint32 `envconfig:"ARGON2ID_SALT_LEN"`
}

// Get loads the configuration from environment variables or from default values
func Get() (*config, error) {
	cfg := &config{
		ServerPort:   ":8080",
		IsProduction: false,

		DatabaseConfig: databaseConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "user",
			Password: "pass",
			DBName:   "file_sharing",
		},

		MinioConfig: minioConfig{
			Endpoint:        "localhost:9000",
			AccessKeyID:     "minioadmin",
			SecretAccessKey: "minioadmin",
			UseSSL:          false,
			Buckets:         map[string]string{"files": "files"},
		},

		JWTConfig: jwtConfig{
			SecretKey:            "jwt_secret_key",
			AccessTokenDuration:  time.Minute * 15,
			RefreshTokenDuration: time.Hour * 24 * 7,
		},

		Argon2idConfig: argon2idConfig{
			Time:    1,
			Memory:  64 * 1024,
			Threads: 4,
			KeyLen:  32,
			SaltLen: 16,
		},
	}

	if err := envconfig.Process("", cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
