package link

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/link"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	LogoURL string `json:"logoUrl"`
	IconKey string `json:"iconKey"`
}
type Item struct {
	ID      s.ID  `json:"id"`
	Version int64 `json:"version"`
	Fields
}

func dto(x *domain.Link) Item {
	return Item{ID: x.ID, Version: x.Version, Fields: Fields{Title: x.Title, URL: x.URL, LogoURL: x.LogoURL, IconKey: x.IconKey}}
}
func (x Fields) entity(root s.Root) *domain.Link {
	return &domain.Link{Root: root, Title: x.Title, URL: x.URL, LogoURL: x.LogoURL, IconKey: x.IconKey}
}
