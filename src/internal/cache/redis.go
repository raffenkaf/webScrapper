package cache

import (
	"context"
	"github.com/redis/go-redis/v9"
	"log"
	"time"
)

var Client *redis.Client

// Config holds Redis connection options (pass from your config loader)
type Config struct {
	Addr     string
	Password string
	DB       int
	Protocol int
}

// Connect initializes the global Redis client
func Connect(config Config) error {
	Client = redis.NewClient(&redis.Options{
		Addr:     config.Addr,
		Password: config.Password,
		DB:       config.DB,
		Protocol: config.Protocol,
	})

	// Ping to verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := Client.Ping(ctx).Err(); err != nil {
		log.Fatal("failed to connect to redis: %w", err)
	}

	return nil
}
