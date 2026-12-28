package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type DBConfig struct {
	Host                  string `envconfig:"DB_HOST" required:"true"`
	Port                  string `envconfig:"DB_PORT" default:"5432"`
	User                  string `envconfig:"DB_USERNAME" required:"true"`
	DBName                string `envconfig:"DB_NAME" required:"true"`
	Password              string `envconfig:"DB_PASSWORD" required:"true"`
	SSLMode               string `envconfig:"DB_SSLMODE" default:"require"`
	ConnectTimeoutSeconds int    `envconfig:"DB_CONNECT_TIMEOUT" default:"5"`
}

func Postgres() (DBConfig, error) {
	var cfg DBConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return DBConfig{}, fmt.Errorf("load PostgreSQL config: %w", err)
	}
	if cfg.ConnectTimeoutSeconds <= 0 {
		return DBConfig{}, fmt.Errorf("DB_CONNECT_TIMEOUT must be a positive integer in seconds")
	}
	return cfg, nil
}
