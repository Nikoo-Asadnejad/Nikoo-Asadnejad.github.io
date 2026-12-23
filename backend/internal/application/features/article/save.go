package article

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/article"
)

type SaveHandler struct{ Transaction command.Transaction }

func (c SaveHandler) Handle(ctx context.Context, x *domain.Article, v int64) error {
	return c.Transaction.Change(ctx, func(w ports.Work) error { return command.Persist(ctx, w.Articles(), x, v) })
}
