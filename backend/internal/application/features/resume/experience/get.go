package experience

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type GetReader interface {
	GetExperienceAdmin(context.Context, s.ID) (Result, error)
}
type GetHandler struct{ Reader GetReader }

func (h GetHandler) Handle(ctx context.Context, id s.ID) (Result, error) {
	if e := security.Require(ctx, "resume.read"); e != nil {
		return Result{}, e
	}
	if !id.Valid() {
		return Result{}, s.Invalid("invalid child ID")
	}
	return h.Reader.GetExperienceAdmin(ctx, id)
}
