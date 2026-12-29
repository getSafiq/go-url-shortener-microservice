package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/getSafiq/go-url-shortener-microservice/internal/domain"
	"github.com/redis/go-redis/v9"
)

// RedisCache implements domain.Cache backed by Redis.
type RedisCache struct {
	client *redis.Client
	prefix string
}

// NewRedisCache creates and verifies a Redis cache connection.
func NewRedisCache(ctx context.Context, addr, password string, db int) (*RedisCache, error) {
	cli := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	if err := cli.Ping(ctx).Err(); err != nil {
		_ = cli.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return &RedisCache{client: cli, prefix: "shorturl:"}, nil
}

func (r *RedisCache) Close() error {
	return r.client.Close()
}

func (r *RedisCache) Get(ctx context.Context, code string) (domain.ShortURL, bool, error) {
	raw, err := r.client.Get(ctx, r.prefix+code).Bytes()
	if errors.Is(err, redis.Nil) {
		return domain.ShortURL{}, false, nil
	}
	if err != nil {
		return domain.ShortURL{}, false, err
	}
	var u domain.ShortURL
	if err := json.Unmarshal(raw, &u); err != nil {
		return domain.ShortURL{}, false, err
	}
	return u, true, nil
}

func (r *RedisCache) Set(ctx context.Context, u domain.ShortURL, ttl time.Duration) error {
	b, err := json.Marshal(u)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, r.prefix+u.Code, b, ttl).Err()
}

func (r *RedisCache) Delete(ctx context.Context, code string) error {
	return r.client.Del(ctx, r.prefix+code).Err()
}
