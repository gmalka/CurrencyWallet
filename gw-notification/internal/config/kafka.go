package config

import (
	"fmt"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

type KafkaConfig struct {
	Brokers  []string `envconfig:"KAFKA_BROKERS" default:"localhost:9092"`
	ClientID string   `envconfig:"KAFKA_CLIENT_ID" default:"gw-notification"`
	GroupID  string   `envconfig:"KAFKA_GROUP_ID" default:"gw-notification"`
	Topic    string   `envconfig:"KAFKA_TOPIC" default:"wallet-events"`
}

func Kafka() (KafkaConfig, error) {
	var cfg KafkaConfig
	if err := envconfig.Process("", &cfg); err != nil {
		return KafkaConfig{}, fmt.Errorf("load Kafka config: %w", err)
	}
	for i, broker := range cfg.Brokers {
		cfg.Brokers[i] = strings.TrimSpace(broker)
		if cfg.Brokers[i] == "" {
			return KafkaConfig{}, fmt.Errorf("KAFKA_BROKERS contains an empty address")
		}
	}
	cfg.Topic = strings.TrimSpace(cfg.Topic)
	cfg.GroupID = strings.TrimSpace(cfg.GroupID)
	return cfg, nil
}
