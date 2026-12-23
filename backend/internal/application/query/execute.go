package query

import (
	"context"
	"fmt"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func List[T any](ctx context.Context, policy caching.Policy, key string, f Filter, load func(context.Context, Filter) (Page[T], error)) (Page[T], error) {
	f, e := f.Normalize()
	if e != nil {
		return Page[T]{}, e
	}
	return caching.Read(ctx, policy, fmt.Sprintf("%s:%d:%d", key, f.Page, f.Limit), f.Search != "", func(ctx context.Context) (Page[T], error) { return load(ctx, f) })
}
func Detail[T any](ctx context.Context, policy caching.Policy, key, slug string, load func(context.Context, string) (T, error)) (T, error) {
	if !s.ValidSlug(slug) {
		var zero T
		return zero, s.ErrNotFound
	}
	return caching.Read(ctx, policy, key+":"+slug, false, func(ctx context.Context) (T, error) { return load(ctx, slug) })
}
