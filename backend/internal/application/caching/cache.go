package caching

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"expvar"
	"fmt"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"time"
)

// Policy is configured at composition time; only application use cases execute cache reads.
type Policy struct {
	Store ports.Cache
	TTL   time.Duration
}

var cacheHits = expvar.NewInt("portfolio_cache_hits_total")
var cacheMisses = expvar.NewInt("portfolio_cache_misses_total")
var cacheFailures = expvar.NewInt("portfolio_cache_failures_total")

// Read captures the generation before querying and never writes an old result to a new generation.
func Read[T any](ctx context.Context, policy Policy, key string, bypass bool, load func(context.Context) (T, error)) (T, error) {
	if policy.Store == nil || bypass {
		return load(ctx)
	}
	generation, e := policy.Store.Generation(ctx)
	if e != nil {
		cacheFailures.Add(1)
		return load(ctx)
	}
	k := fmt.Sprintf("portfolio:v2:%s:%x", generation, sha256.Sum256([]byte(key)))
	if raw, e := policy.Store.Get(ctx, k); e == nil {
		var v T
		if json.Unmarshal(raw, &v) == nil {
			cacheHits.Add(1)
			return v, nil
		}
	}
	cacheMisses.Add(1)
	v, e := load(ctx)
	if e == nil {
		if raw, m := json.Marshal(v); m == nil && len(raw) <= 2<<20 {
			ttl := policy.TTL
			if ttl <= 0 {
				ttl = 5 * time.Minute
			}
			ttl += time.Duration(time.Now().UnixNano() % int64(10*time.Second))
			if e := policy.Store.Set(ctx, k, raw, ttl); e != nil {
				cacheFailures.Add(1)
			}
		}
	}
	return v, e
}
