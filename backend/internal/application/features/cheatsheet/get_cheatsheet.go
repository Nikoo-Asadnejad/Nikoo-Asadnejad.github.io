package cheatsheet

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/query"
)

type GetCheatSheetReader interface {
	CheatSheet(context.Context, string) (CheatSheet, error)
}
type GetCheatSheetHandler struct {
	Reader GetCheatSheetReader
	Cache  caching.Policy
}

func (h GetCheatSheetHandler) Handle(ctx context.Context, slug string) (CheatSheet, error) {
	return query.Detail(ctx, h.Cache, "cheat-sheet", slug, h.Reader.CheatSheet)
}
