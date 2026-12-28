package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type MongoConfig struct {
	URI        string `envconfig:"MONGO_URI" default:"mongodb://127.0.0.1:27017"`
	Database   string `envconfig:"MONGO_DATABASE" default:"gw_notification"`
	Collection string `envconfig:"MONGO_COLLECTION" default:"operations"`
}

func Mongo() (MongoConfig, error) {
	var cfg MongoConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return MongoConfig{}, fmt.Errorf("load MongoDB config: %w", err)
	}
	return cfg, nil
}
