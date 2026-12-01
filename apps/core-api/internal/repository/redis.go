package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/proptech-gis/core-api/internal/model"
	"github.com/redis/go-redis/v9"
)

type RedisRepo struct {
	client *redis.Client
}

func NewRedisRepo(ctx context.Context, redisURL string) (*RedisRepo, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(opts)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	return &RedisRepo{client: client}, nil
}

func (r *RedisRepo) Close() error {
	return r.client.Close()
}

func (r *RedisRepo) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *RedisRepo) GetRegistryCache(ctx context.Context, pnu, dongHo string) (*model.RegistryCacheEntry, bool, error) {
	raw, err := r.client.Get(ctx, cacheKey(pnu, dongHo)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, false, nil
		}
		return nil, false, err
	}
	var entry model.RegistryCacheEntry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return nil, false, err
	}
	return &entry, true, nil
}

func (r *RedisRepo) SetRegistryCache(ctx context.Context, entry model.RegistryCacheEntry, ttl time.Duration) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, cacheKey(entry.PNU, entry.DongHo), data, ttl).Err()
}

func (r *RedisRepo) DeleteRegistryCache(ctx context.Context, pnu, dongHo string) error {
	return r.client.Del(ctx, cacheKey(pnu, dongHo)).Err()
}

func (r *RedisRepo) ClaimWebhookReplay(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return r.client.SetNX(ctx, "webhook:replay:"+key, "1", ttl).Result()
}

func (r *RedisRepo) Publish(ctx context.Context, stream string, payload map[string]any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return r.client.XAdd(ctx, &redis.XAddArgs{
		Stream: stream,
		Values: map[string]any{
			"payload": string(data),
		},
	}).Err()
}
