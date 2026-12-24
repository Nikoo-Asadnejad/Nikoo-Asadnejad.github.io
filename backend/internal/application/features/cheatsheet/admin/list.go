package admin

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
)

type ListReader interface {
	AdminCheatSheets(context.Context, query.Filter) (query.Page[Item], error)
}
type ListHandler struct{ Reader ListReader }

func (h ListHandler) Handle(ctx context.Context, f query.Filter) (query.Page[Item], error) {
	if e := security.Require(ctx, "cheat_sheets.read"); e != nil {
		return query.Page[Item]{}, e
	}
	f, e := f.Normalize()
	if e != nil {
		return query.Page[Item]{}, e
	}
	return h.Reader.AdminCheatSheets(ctx, f)
}
