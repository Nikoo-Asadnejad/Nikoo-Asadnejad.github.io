package command

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
)

type Transaction struct {
	UOW         ports.UnitOfWork
	AfterCommit func(context.Context)
}

func (c Transaction) Change(ctx context.Context, fn func(ports.Work) error) error {
	e := c.UOW.Within(ctx, func(w ports.Work) error {
		if e := fn(w); e != nil {
			return e
		}
		return w.EnqueueInvalidation(ctx)
	})
	if e == nil && c.AfterCommit != nil {
		c.AfterCommit(ctx)
	}
	return e
}
