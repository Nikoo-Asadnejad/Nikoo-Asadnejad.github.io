package security

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Operation struct {
	RequestID string
	Action    string
	TargetID  s.ID
}
type operationKey struct{}

func WithOperation(ctx context.Context, o Operation) context.Context {
	return context.WithValue(ctx, operationKey{}, o)
}
func CurrentOperation(ctx context.Context) Operation {
	o, _ := ctx.Value(operationKey{}).(Operation)
	return o
}
