package article

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
)

type GetArticleReader interface {
	Article(context.Context, string) (Article, error)
}
type GetArticleHandler struct {
	Reader GetArticleReader
	Cache  caching.Policy
}

func (h GetArticleHandler) Handle(ctx context.Context, slug string) (Article, error) {
	return query.Detail(ctx, h.Cache, "article", slug, h.Reader.Article)
}
