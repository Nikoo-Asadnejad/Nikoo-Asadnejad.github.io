package admin

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	feature "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/cheatsheet"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
)

type ReorderHandler struct{ Transaction command.Transaction }

func (h ReorderHandler) Handle(ctx context.Context, changes []command.OrderChange) error {
	if e := security.Require(ctx, "cheat_sheets.update"); e != nil {
		return e
	}
	return (feature.ReorderHandler{Transaction: h.Transaction}).Handle(ctx, changes)
}
