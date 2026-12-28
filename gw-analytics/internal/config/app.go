package config

import (
	"fmt"
	"net"
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog"
)

type AppConfig struct {
	HTTPHost          string        `envconfig:"HTTP_HOST" default:"0.0.0.0"`
	HTTPPort          uint16        `envconfig:"HTTP_PORT" default:"8081"`
	LogLevel          zerolog.Level `envconfig:"LOG_LEVEL" default:"info"`
	ReadHeaderTimeout time.Duration `envconfig:"HTTP_READ_HEADER_TIMEOUT" default:"5s"`
	ReadTimeout       time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"10s"`
	WriteTimeout      time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"15s"`
	IdleTimeout       time.Duration `envconfig:"HTTP_IDLE_TIMEOUT" default:"60s"`
	ShutdownTimeout   time.Duration `envconfig:"SHUTDOWN_TIMEOUT" default:"5s"`
}

func App() (AppConfig, error) {
	var cfg AppConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return AppConfig{}, fmt.Errorf("load application config: %w", err)
	}
	if cfg.HTTPPort == 0 {
		return AppConfig{}, fmt.Errorf("HTTP_PORT must be positive")
	}
	if cfg.ShutdownTimeout <= 0 {
		return AppConfig{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be positive")
	}
	return cfg, nil
}

func (cfg AppConfig) HTTPAddress() string {
	return net.JoinHostPort(cfg.HTTPHost, fmt.Sprint(cfg.HTTPPort))
}
