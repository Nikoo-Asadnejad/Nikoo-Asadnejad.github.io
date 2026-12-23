package command

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type repository[T any] interface {
	GetByID(context.Context, s.ID) (*T, error)
	Add(context.Context, *T) error
	Save(context.Context, *T, int64) error
}

func Persist[T any](ctx context.Context, r repository[T], x *T, expected int64) error {
	if expected == 0 {
		return r.Add(ctx, x)
	}
	return r.Save(ctx, x, expected)
}
