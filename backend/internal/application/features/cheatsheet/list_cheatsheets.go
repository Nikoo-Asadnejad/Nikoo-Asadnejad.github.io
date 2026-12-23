package cheatsheet

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
)

type ListCheatSheetsReader interface {
	CheatSheets(context.Context, query.Filter) (query.Page[CheatSheet], error)
}
type ListCheatSheetsHandler struct {
	Reader ListCheatSheetsReader
	Cache  caching.Policy
}

func (h ListCheatSheetsHandler) Handle(ctx context.Context, filter query.Filter) (query.Page[CheatSheet], error) {
	return query.List(ctx, h.Cache, "cheat-sheets", filter, h.Reader.CheatSheets)
}
