package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gmalka/currency-wallet/gw-notification/internal/config"
	"github.com/gmalka/currency-wallet/gw-notification/models"
	"github.com/rs/zerolog/log"
	"github.com/twmb/franz-go/pkg/kgo"
)

const batchSize = 1000

type Consumer struct {
	client  *kgo.Client
	service NotificationService
	topic   string
	groupID string
}

func NewConsumer(cfg config.KafkaConfig, service NotificationService) (*Consumer, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ClientID(cfg.ClientID),
		kgo.AllowAutoTopicCreation(),
		kgo.ConsumerGroup(cfg.GroupID),
		kgo.ConsumeTopics(cfg.Topic),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)
	if err != nil {
		return nil, fmt.Errorf("create Kafka consumer for topic %q, group %q: %w", cfg.Topic, cfg.GroupID, err)
	}
	return &Consumer{client: client, service: service, topic: cfg.Topic, groupID: cfg.GroupID}, nil
}

func (c *Consumer) Run(ctx context.Context) error {
	defer c.client.CloseAllowingRebalance()

	for {
		fetches := c.client.PollRecords(ctx, batchSize)
		if ctx.Err() != nil {
			return nil
		}
		if err := fetches.Err(); err != nil {
			return fmt.Errorf("fetch Kafka records from topic %q, group %q: %w", c.topic, c.groupID, err)
		}

		records := fetches.Records()
		events := make([]models.WalletEvent, 0, len(records))
		for _, record := range records {
			var event models.WalletEvent
			if err := json.Unmarshal(record.Value, &event); err != nil {
				log.Warn().Err(err).
					Str("topic", record.Topic).
					Int32("partition", record.Partition).
					Int64("offset", record.Offset).
					Msg("Skipping wallet event after JSON decoding failed")
				continue
			}
			events = append(events, event)
		}

		if err := c.service.SaveOperations(ctx, events); err != nil {
			return err
		}
		if err := c.client.CommitRecords(ctx, records...); err != nil {
			return fmt.Errorf("commit Kafka offsets for %d records from topic %q, group %q: %w",
				len(records), c.topic, c.groupID, err)
		}
		c.client.AllowRebalance()
	}
}
