package redis

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/config"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/redis/go-redis/v9"
)

type Client struct {
	client *redis.Client
	ttl    time.Duration
}

func NewClient(cfg config.RedisConfig) *Client {
	client := redis.NewClient(&redis.Options{
		Addr:                  cfg.Address,
		Username:              cfg.Username,
		Password:              cfg.Password,
		DB:                    cfg.DB,
		ContextTimeoutEnabled: true,
	})
	return &Client{client: client, ttl: cfg.RatesTTL}
}

func (c *Client) Add(ctx context.Context, key string, value []byte) error {
	if err := c.client.Set(ctx, key, value, c.ttl).Err(); err != nil {
		return errorcustom.ErrRedisWrite.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return nil
}

func (c *Client) Get(ctx context.Context, key string) ([]byte, bool, error) {
	data, err := c.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, errorcustom.ErrRedisRead.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return data, true, nil
}

func (c *Client) Close() error {
	if err := c.client.Close(); err != nil {
		return errorcustom.ErrRedisClose.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return nil
}
