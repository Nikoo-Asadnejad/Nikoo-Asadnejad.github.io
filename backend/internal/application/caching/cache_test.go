package caching

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeCache struct {
	mu     sync.Mutex
	gen    string
	items  map[string][]byte
	broken bool
}

func (c *fakeCache) Generation(context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.broken {
		return "", errors.New("offline")
	}
	return c.gen, nil
}
func (c *fakeCache) Get(_ context.Context, k string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.items[k]
	if !ok {
		return nil, errors.New("miss")
	}
	return v, nil
}
func (c *fakeCache) Set(_ context.Context, k string, v []byte, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[k] = v
	return nil
}
func (c *fakeCache) Invalidate(context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.gen = "new"
	return nil
}
func (c *fakeCache) Ping(context.Context) error { return nil }
func TestOldReadCannotPopulateNewGeneration(t *testing.T) {
	ctx := context.Background()
	c := &fakeCache{gen: "old", items: map[string][]byte{}}
	q := Policy{Store: c}
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		_, _ = Read(ctx, q, "project", false, func(context.Context) (string, error) { close(started); <-release; return "old", nil })
	}()
	<-started
	_ = c.Invalidate(ctx)
	close(release)
	<-done
	calls := 0
	fetch := func(context.Context) (string, error) { calls++; return "fresh", nil }
	for i := 0; i < 2; i++ {
		v, e := Read(ctx, q, "project", false, fetch)
		if e != nil || v != "fresh" {
			t.Fatal(v, e)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
	c.broken = true
	v, e := Read(ctx, q, "project", false, fetch)
	if e != nil || v != "fresh" || calls != 2 {
		t.Fatal(v, e, calls)
	}
}
