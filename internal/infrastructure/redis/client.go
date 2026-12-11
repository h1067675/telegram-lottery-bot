package redis

import (
	"context"
	"fmt"
	"log/slog"
	"lottery-bot/internal/config"

	"github.com/redis/go-redis/v9"
)

func New(cfg config.RedisConfig, log *slog.Logger) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       0,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	log.Info("connected to redis")
	return rdb, nil
}
