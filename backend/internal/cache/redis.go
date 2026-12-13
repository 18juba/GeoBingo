package cache

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	RedisOperationTimeout   = 250 * time.Millisecond
	RedisStartupPingTimeout = time.Second
)

func NewRedisClient(ctx context.Context) (*redis.Client, error) {
	address := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	if address == "" {
		return nil, fmt.Errorf("variável REDIS_ADDR não foi definida")
	}

	redisDB := 0
	if value := strings.TrimSpace(os.Getenv("REDIS_DB")); value != "" {
		var err error
		redisDB, err = strconv.Atoi(value)
		if err != nil {
			return nil, fmt.Errorf("variável REDIS_DB inválida: %w", err)
		}
	}

	client := redis.NewClient(&redis.Options{
		Addr:                  address,
		Password:              os.Getenv("REDIS_PASS"),
		DB:                    redisDB,
		MaxRetries:            -1,
		DialerRetries:         1,
		DialTimeout:           RedisOperationTimeout,
		ReadTimeout:           RedisOperationTimeout,
		WriteTimeout:          RedisOperationTimeout,
		PoolTimeout:           RedisOperationTimeout,
		ContextTimeoutEnabled: true,
	})

	if ctx == nil {
		ctx = context.Background()
	}
	pingContext, cancel := context.WithTimeout(ctx, RedisStartupPingTimeout)
	defer cancel()
	if err := client.Ping(pingContext).Err(); err != nil {
		return client, fmt.Errorf("redis não respondeu ao ping inicial: %w", err)
	}

	return client, nil
}
