package config

import (
	"fmt"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

type GRPCConfig struct {
	Address string `envconfig:"EXCHANGER_GRPC_ADDRESS" default:"localhost:50051"`
}

func GRPC() (GRPCConfig, error) {
	var cfg GRPCConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return GRPCConfig{}, fmt.Errorf("load gRPC config: %w", err)
	}
	cfg.Address = strings.TrimSpace(cfg.Address)
	if cfg.Address == "" {
		return GRPCConfig{}, fmt.Errorf("EXCHANGER_GRPC_ADDRESS must not be empty")
	}
	return cfg, nil
}
