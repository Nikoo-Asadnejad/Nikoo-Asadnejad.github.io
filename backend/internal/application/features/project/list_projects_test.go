package project

import (
	"context"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"testing"
	"time"
)

type listReaderStub struct{ normal, featured int }

func (r *listReaderStub) Projects(_ context.Context, f query.Filter, featured bool) (query.Page[Project], error) {
	slug := "normal"
	if featured {
		r.featured++
		slug = "featured"
	} else {
		r.normal++
	}
	return query.Page[Project]{Items: []Project{{Slug: slug}}, Page: f.Page, Limit: f.Limit, Total: 1}, nil
}

type cacheStub struct {
	values  map[string][]byte
	enabled bool
}

func (c *cacheStub) Generation(context.Context) (string, error) {
	if !c.enabled {
		return "", errors.New("offline")
	}
	return "generation", nil
}
func (c *cacheStub) Get(_ context.Context, key string) ([]byte, error) {
	v, ok := c.values[key]
	if !ok {
		return nil, errors.New("miss")
	}
	return v, nil
}
func (c *cacheStub) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	c.values[key] = value
	return nil
}
func (c *cacheStub) Invalidate(context.Context) error { return nil }
func (c *cacheStub) Ping(context.Context) error       { return nil }

func TestListUseCasesOwnCaching(t *testing.T) {
	ctx := context.Background()
	reader := &listReaderStub{}
	cache := &cacheStub{values: map[string][]byte{}, enabled: true}
	policy := caching.Policy{Store: cache}
	list := ListProjectsHandler{Reader: reader, Cache: policy}
	featured := ListFeaturedHandler{Reader: reader, Cache: policy}
	for i := 0; i < 2; i++ {
		v, e := list.Handle(ctx, query.Filter{})
		if e != nil || v.Items[0].Slug != "normal" || v.Page != 1 || v.Limit != 20 {
			t.Fatalf("normal: %+v %v", v, e)
		}
		v, e = featured.Handle(ctx, query.Filter{Page: 1, Limit: 20})
		if e != nil || v.Items[0].Slug != "featured" {
			t.Fatalf("featured: %+v %v", v, e)
		}
	}
	if reader.normal != 1 || reader.featured != 1 {
		t.Fatalf("handlers did not cache independently: %+v", reader)
	}
	for i := 0; i < 2; i++ {
		if _, e := list.Handle(ctx, query.Filter{Search: " project "}); e != nil {
			t.Fatal(e)
		}
	}
	if reader.normal != 3 {
		t.Fatal("free-text search should bypass cache")
	}
	if _, e := list.Handle(ctx, query.Filter{Limit: 101}); e == nil || reader.normal != 3 {
		t.Fatal("validation must precede repository access")
	}
	cache.enabled = false
	if _, e := featured.Handle(ctx, query.Filter{}); e != nil || reader.featured != 2 {
		t.Fatal("cache outage must fall back to repository", e)
	}
}
