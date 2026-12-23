package cache

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/redis/go-redis/v9"
	"time"
)

type Redis struct{ Client *redis.Client }

const generationKey = "portfolio:v1:generation"

func (r Redis) Generation(ctx context.Context) (string, error) {
	v, e := r.Client.Get(ctx, generationKey).Result()
	if e == redis.Nil {
		v = string(s.NewID())
		ok, e := r.Client.SetNX(ctx, generationKey, v, 0).Result()
		if e != nil {
			return "", e
		}
		if !ok {
			return r.Client.Get(ctx, generationKey).Result()
		}
		return v, nil
	}
	return v, e
}
func (r Redis) Get(ctx context.Context, key string) ([]byte, error) {
	return r.Client.Get(ctx, key).Bytes()
}
func (r Redis) Set(ctx context.Context, key string, v []byte, ttl time.Duration) error {
	return r.Client.Set(ctx, key, v, ttl).Err()
}
func (r Redis) Invalidate(ctx context.Context) error {
	return r.Client.Set(ctx, generationKey, string(s.NewID()), 0).Err()
}
func (r Redis) Ping(ctx context.Context) error { return r.Client.Ping(ctx).Err() }
