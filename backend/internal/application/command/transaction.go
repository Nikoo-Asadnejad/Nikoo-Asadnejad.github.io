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
	return c.ChangeIf(ctx, fn, func() bool { return true })
}
func (c Transaction) ChangeIf(ctx context.Context, fn func(ports.Work) error, public func() bool) error {
	changed := false
	e := c.UOW.Within(ctx, func(w ports.Work) error {
		if e := fn(w); e != nil {
			return e
		}
		changed = public()
		if changed {
			if e := w.EnqueueInvalidation(ctx); e != nil {
				return e
			}
			if e := w.EnqueueRebuild(ctx); e != nil {
				return e
			}
		}
		return w.RecordAudit(ctx)
	})
	if e == nil && changed && c.AfterCommit != nil {
		c.AfterCommit(ctx)
	}
	return e
}
