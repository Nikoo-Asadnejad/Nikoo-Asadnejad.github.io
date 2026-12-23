package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"net/http"
)

type ProjectEndpoints struct {
	List     func(context.Context, query.Filter) (query.Page[project.Project], error)
	Featured func(context.Context, query.Filter) (query.Page[project.Project], error)
	Get      func(context.Context, string) (project.Project, error)
}

func (e ProjectEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.List != nil {
		mux.HandleFunc("GET "+prefix+"/projects", listing(e.List))
	}
	if e.Featured != nil {
		mux.HandleFunc("GET "+prefix+"/projects/featured", listing(e.Featured))
	}
	if e.Get != nil {
		mux.HandleFunc("GET "+prefix+"/projects/{slug}", detail(e.Get))
	}
}
