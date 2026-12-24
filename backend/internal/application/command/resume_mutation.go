package command

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

func MutateResume(ctx context.Context, t Transaction, expected int64, fn func(ports.Work, *resume.Resume) error) (int64, error) {
	if e := security.Require(ctx, "resume.update"); e != nil {
		return 0, e
	}
	if expected < 1 {
		return 0, s.Invalid("expected version required")
	}
	e := t.Change(ctx, func(w ports.Work) error {
		x, e := w.Resumes().Get(ctx)
		if e != nil {
			return e
		}
		if x.Version != expected {
			return s.ErrConflict
		}
		if e = fn(w, x); e != nil {
			return e
		}
		return w.Resumes().Save(ctx, x, expected)
	})
	if e != nil {
		return 0, e
	}
	return expected + 1, nil
}
