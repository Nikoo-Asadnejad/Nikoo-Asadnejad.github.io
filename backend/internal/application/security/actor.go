package security

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Actor struct {
	AuthVersion                 int64
	IsOwner, MustChangePassword bool
	ID, SessionID               s.ID
	Permissions                 []string
}
type actorKey struct{}

func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, a)
}
func Current(ctx context.Context) (Actor, error) {
	a, ok := ctx.Value(actorKey{}).(Actor)
	if !ok || !a.ID.Valid() {
		return Actor{}, s.ErrUnauthorized
	}
	return a, nil
}
func Require(ctx context.Context, permission string) error {
	a, e := Current(ctx)
	if e != nil {
		return e
	}
	if a.MustChangePassword {
		return s.ErrForbidden
	}
	for _, p := range a.Permissions {
		if p == permission {
			return nil
		}
	}
	return s.ErrForbidden
}
