package kafka

import (
	"context"
	"net/http"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/config"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/twmb/franz-go/pkg/kgo"
)

type Client struct {
	client *kgo.Client
	topic  string
}

func NewClient(cfg config.KafkaConfig) (*Client, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ClientID(cfg.ClientID),
		kgo.AllowAutoTopicCreation(),
	)
	if err != nil {
		return nil, errorcustom.ErrKafkaClient.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return &Client{client: client, topic: cfg.Topic}, nil
}

func (c *Client) send(ctx context.Context, key, value []byte) error {
	record := &kgo.Record{
		Topic: c.topic,
		Key:   key,
		Value: value,
	}
	result := make(chan error, 1)
	c.client.Produce(ctx, record, func(_ *kgo.Record, err error) {
		result <- err
	})

	var err error
	select {
	case err = <-result:
	case <-ctx.Done():
		err = ctx.Err()
	}
	if err != nil {
		return errorcustom.ErrKafkaSend.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return nil
}

func (c *Client) Close() {
	c.client.Close()
}
