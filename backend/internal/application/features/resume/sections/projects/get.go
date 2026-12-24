package projects

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Result struct {
	ResumeVersion int64  `json:"resumeVersion"`
	Value         []s.ID `json:"value"`
}
type GetHandler struct{ UOW ports.UnitOfWork }

func (h GetHandler) Handle(ctx context.Context) (Result, error) {
	var out Result
	if e := security.Require(ctx, "resume.read"); e != nil {
		return out, e
	}
	e := h.UOW.Within(ctx, func(w ports.Work) error {
		x, e := w.Resumes().Get(ctx)
		if e == nil {
			out = Result{ResumeVersion: x.Version, Value: x.ProjectIDs}
		}
		return e
	})
	return out, e
}
