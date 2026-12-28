package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type RedisConfig struct {
	Address  string        `envconfig:"REDIS_ADDRESS" default:"localhost:6379"`
	Username string        `envconfig:"REDIS_USERNAME"`
	Password string        `envconfig:"REDIS_PASSWORD"`
	DB       int           `envconfig:"REDIS_DB" default:"0"`
	RatesTTL time.Duration `envconfig:"REDIS_RATES_TTL" default:"30s"`
}

func Redis() (RedisConfig, error) {
	var cfg RedisConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return RedisConfig{}, fmt.Errorf("load Redis config: %w", err)
	}
	cfg.Address = strings.TrimSpace(cfg.Address)
	if cfg.Address == "" {
		return RedisConfig{}, fmt.Errorf("REDIS_ADDRESS must not be empty")
	}
	if cfg.DB < 0 {
		return RedisConfig{}, fmt.Errorf("REDIS_DB must not be negative")
	}
	if cfg.RatesTTL <= 0 {
		return RedisConfig{}, fmt.Errorf("REDIS_RATES_TTL must be positive")
	}
	return cfg, nil
}
