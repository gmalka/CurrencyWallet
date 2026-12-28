package config

import (
	"fmt"
	"net"
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog"
)

type AppConfig struct {
	GRPCHost        string        `envconfig:"GRPC_HOST" default:"0.0.0.0"`
	GRPCPort        uint16        `envconfig:"GRPC_PORT" default:"50051"`
	LogLevel        zerolog.Level `envconfig:"LOG_LEVEL" default:"info"`
	ShutdownTimeout time.Duration `envconfig:"SHUTDOWN_TIMEOUT" default:"5s"`
}

func App() (AppConfig, error) {
	var cfg AppConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return AppConfig{}, fmt.Errorf("load application config: %w", err)
	}
	if cfg.GRPCPort == 0 {
		return AppConfig{}, fmt.Errorf("GRPC_PORT must be positive")
	}
	if cfg.ShutdownTimeout <= 0 {
		return AppConfig{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be positive")
	}
	return cfg, nil
}

func (cfg AppConfig) GRPCAddress() string {
	return net.JoinHostPort(cfg.GRPCHost, fmt.Sprint(cfg.GRPCPort))
}
