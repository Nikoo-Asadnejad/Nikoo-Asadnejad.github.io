package group

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type GetHandler struct{ UOW ports.UnitOfWork }

func (h GetHandler) Handle(ctx context.Context, id s.ID) (Result, error) {
	if !id.Valid() {
		return Result{}, s.Invalid("invalid group ID")
	}
	list, e := (ListHandler{UOW: h.UOW}).Handle(ctx)
	if e != nil {
		return Result{}, e
	}
	for _, g := range list.Items {
		if g.ID == id {
			return Result{ResumeVersion: list.ResumeVersion, Item: g}, nil
		}
	}
	return Result{}, s.ErrNotFound
}
