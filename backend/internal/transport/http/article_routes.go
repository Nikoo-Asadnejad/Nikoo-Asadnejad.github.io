package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/article"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"net/http"
)

type ArticleEndpoints struct {
	List     func(context.Context, query.Filter) (query.Page[article.Article], error)
	Featured func(context.Context, query.Filter) (query.Page[article.Article], error)
	Get      func(context.Context, string) (article.Article, error)
}

func (e ArticleEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.List != nil {
		mux.HandleFunc("GET "+prefix+"/articles", listing(e.List))
	}
	if e.Featured != nil {
		mux.HandleFunc("GET "+prefix+"/articles/featured", listing(e.Featured))
	}
	if e.Get != nil {
		mux.HandleFunc("GET "+prefix+"/articles/{slug}", detail(e.Get))
	}
}
