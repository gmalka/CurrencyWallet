package config

import (
	"fmt"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

type ClickHouseConfig struct {
	Address  string `envconfig:"CLICKHOUSE_ADDRESS" default:"127.0.0.1:9000"`
	Database string `envconfig:"CLICKHOUSE_DATABASE" default:"gw_analytics"`
	Username string `envconfig:"CLICKHOUSE_USERNAME" default:"default"`
	Password string `envconfig:"CLICKHOUSE_PASSWORD"`
}

func ClickHouse() (ClickHouseConfig, error) {
	var cfg ClickHouseConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return ClickHouseConfig{}, fmt.Errorf("load ClickHouse config: %w", err)
	}
	cfg.Address = strings.TrimSpace(cfg.Address)
	cfg.Database = strings.TrimSpace(cfg.Database)
	if cfg.Database == "" {
		return ClickHouseConfig{}, fmt.Errorf("CLICKHOUSE_DATABASE must not be empty")
	}
	return cfg, nil
}
