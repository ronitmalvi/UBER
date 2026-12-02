// Package redis provides Redis client initialization and utility functions.
package redis

import (
	"context"
	"crypto/tls"
	"fmt"

	goredis "github.com/redis/go-redis/v9"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/config"
)

func Connect(cfg *config.Config) (*goredis.Client, error) {

	options := &goredis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Username: cfg.RedisUsername,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}

	// Managed Redis (Upstash, Redis Cloud with TLS, ...) requires an encrypted connection.
	if cfg.RedisTLS {
		options.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: cfg.RedisHost,
		}
	}

	client := goredis.NewClient(options)

	ctx := context.Background()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return client, nil
}