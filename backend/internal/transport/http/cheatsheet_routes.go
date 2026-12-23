package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/cheatsheet"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
	"net/http"
)

type CheatSheetEndpoints struct {
	List func(context.Context, query.Filter) (query.Page[cheatsheet.CheatSheet], error)
	Get  func(context.Context, string) (cheatsheet.CheatSheet, error)
}

func (e CheatSheetEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.List != nil {
		mux.HandleFunc("GET "+prefix+"/cheat-sheets", listing(e.List))
	}
	if e.Get != nil {
		mux.HandleFunc("GET "+prefix+"/cheat-sheets/{slug}", detail(e.Get))
	}
}
