package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type AuthConfig struct {
	Secret     string        `envconfig:"JWT_SECRET" required:"true"`
	AccessTTL  time.Duration `envconfig:"JWT_ACCESS_TTL" default:"15m"`
	RefreshTTL time.Duration `envconfig:"JWT_REFRESH_TTL" default:"720h"`
}

func Auth() (AuthConfig, error) {
	var cfg AuthConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return AuthConfig{}, fmt.Errorf("load auth config: %w", err)
	}
	return cfg, nil
}
