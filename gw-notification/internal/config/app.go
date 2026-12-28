package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog"
)

type AppConfig struct {
	LogLevel        zerolog.Level `envconfig:"LOG_LEVEL" default:"info"`
	MinAmount       float64       `envconfig:"MIN_AMOUNT" default:"30000"`
	ShutdownTimeout time.Duration `envconfig:"SHUTDOWN_TIMEOUT" default:"5s"`
}

func App() (AppConfig, error) {
	var cfg AppConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return AppConfig{}, fmt.Errorf("load application config: %w", err)
	}
	if cfg.MinAmount <= 0 {
		return AppConfig{}, fmt.Errorf("MIN_AMOUNT must be positive")
	}
	if cfg.ShutdownTimeout <= 0 {
		return AppConfig{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be positive")
	}
	return cfg, nil
}
