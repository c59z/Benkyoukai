package initialize

import (
	"context"
	"log"
	"time"

	"benkyou_go/internal/config"
	"benkyou_go/internal/database"
	"github.com/redis/go-redis/v9"
)

func InitRedis(cfg config.Redis) *redis.Client {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client, err := database.ConnectRedis(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Print("Redis connected")
	return client
}
