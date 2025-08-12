package redis

import (
	"context"
	"github.com/redis/go-redis/v9"
	"logging/config"
	"time"
)

type RedisClienter interface {
	BlacklistToken(ctx context.Context, tokenID string, expireAt time.Time) error
	IsTokenBlackListed(ctx context.Context, tokenID string) (bool, error)
}
type RedisStore struct {
	Client *redis.Client
}

func NewRedisStoreClient(config config.Config) RedisClienter {
	return &RedisStore{
		Client: redis.NewClient(&redis.Options{
			Addr:     config.RedisAddress,
			Password: "", // no password set
			DB:       0,
		}),
	}
}

func (r *RedisStore) BlacklistToken(ctx context.Context, tokenID string, expireAt time.Time) error {
	redisKey := config.BlacklistPrefix + tokenID
	now := time.Now()
	ttl := expireAt.Sub(now)
	return r.Client.Set(ctx, redisKey, "1", ttl).Err()
}

func (r *RedisStore) IsTokenBlackListed(ctx context.Context, tokenID string) (bool, error) {
	redisKey := config.BlacklistPrefix + tokenID
	exists, err := r.Client.Exists(ctx, redisKey).Result()
	if err != nil {
		return false, err
	}
	return exists == 1, nil
}
