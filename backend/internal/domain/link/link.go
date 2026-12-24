package link

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Link struct {
	s.Root
	Title, URL, LogoURL, IconKey string
}

func (x Link) Validate() error {
	if e := x.Root.Validate(); e != nil {
		return e
	}
	if !s.Required(x.Title, 160) || !s.URL(x.URL, false, false) || !s.URL(x.LogoURL, true, true) {
		return s.Invalid("invalid link")
	}
	return nil
}

type Repository interface {
	GetByID(context.Context, s.ID) (*Link, error)
	Add(context.Context, *Link) error
	Save(context.Context, *Link, int64) error
	Delete(context.Context, s.ID, int64) error
}
