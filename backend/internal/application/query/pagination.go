package query

import (
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"strings"
)

type Filter struct {
	Page, Limit int
	Search      string
}

func (f Filter) Normalize() (Filter, error) {
	if f.Page == 0 {
		f.Page = 1
	}
	if f.Limit == 0 {
		f.Limit = 20
	}
	f.Search = strings.TrimSpace(f.Search)
	if f.Page < 1 || f.Page > 10000 || f.Limit < 1 || f.Limit > 100 || len(f.Search) > 200 {
		return f, s.Invalid("invalid page, limit or search")
	}
	return f, nil
}

type Page[T any] struct {
	Items []T   `json:"items"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}
