package postgres

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/link"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type LinkRow struct {
	Base
	Title, URL, LogoURL, IconKey string
}

func (LinkRow) TableName() string { return "links" }
func toLink(x *link.Link) LinkRow {
	return LinkRow{Base: base(x.Root), Title: x.Title, URL: x.URL, LogoURL: x.LogoURL, IconKey: x.IconKey}
}
func fromLink(m LinkRow) *link.Link {
	return &link.Link{Root: root(m.Base), Title: m.Title, URL: m.URL, LogoURL: m.LogoURL, IconKey: m.IconKey}
}
func (w Work) Links() link.Repository {
	return repository[link.Link, LinkRow]{w.DB, toLink, fromLink, func(x *link.Link) error { return x.Validate() }, nil, nil, func(x *link.Link) s.ID { return x.ID }}
}
