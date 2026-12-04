package database

import (
	"context"
	"fmt"
	"time"

	"benkyou_go/internal/config"
	"github.com/redis/go-redis/v9"
)

// ConnectRedis uses the existing v9 client and verifies that the cache is reachable.
func ConnectRedis(ctx context.Context, cfg config.Redis) (*redis.Client, error) {
	if cfg.Address == "" || cfg.DB < 0 {
		return nil, fmt.Errorf("invalid Redis address or database")
	}
	client := redis.NewClient(&redis.Options{
		Addr: cfg.Address, Password: cfg.Password, DB: cfg.DB,
		DialTimeout: 5 * time.Second,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("ping Redis: %w", err)
	}
	return client, nil
}
