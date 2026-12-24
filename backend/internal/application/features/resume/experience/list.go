package experience

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
)

type ListReader interface {
	ListExperiencesAdmin(context.Context) (ListResult, error)
}
type ListHandler struct{ Reader ListReader }

func (h ListHandler) Handle(ctx context.Context) (ListResult, error) {
	if e := security.Require(ctx, "resume.read"); e != nil {
		return ListResult{}, e
	}
	return h.Reader.ListExperiencesAdmin(ctx)
}
