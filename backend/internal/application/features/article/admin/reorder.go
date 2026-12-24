package admin

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	feature "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/article"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
)

type ReorderHandler struct{ Transaction command.Transaction }

func (h ReorderHandler) Handle(ctx context.Context, changes []command.OrderChange) error {
	if e := security.Require(ctx, "articles.update"); e != nil {
		return e
	}
	return (feature.ReorderHandler{Transaction: h.Transaction}).Handle(ctx, changes)
}
