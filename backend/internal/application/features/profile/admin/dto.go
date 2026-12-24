package admin

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/profile"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Image struct {
	URL     string `json:"url"`
	AltText string `json:"altText"`
	Width   *int   `json:"width"`
	Height  *int   `json:"height"`
}

func (x Image) entity() s.ImageReference {
	return s.ImageReference{URL: x.URL, AltText: x.AltText, Width: x.Width, Height: x.Height}
}
func image(x s.ImageReference) Image { return Image{x.URL, x.AltText, x.Width, x.Height} }

type Fields struct {
	Name              string `json:"name"`
	LocalizedName     string `json:"localizedName"`
	Title             string `json:"title"`
	Summary           string `json:"summary"`
	Location          string `json:"location"`
	Image             Image  `json:"image"`
	HighlightSkillIDs []s.ID `json:"highlightSkillIds"`
	LinkIDs           []s.ID `json:"linkIds"`
}
type Item struct {
	ID      s.ID  `json:"id"`
	Version int64 `json:"version"`
	Fields
}

func FromEntity(x *domain.Profile) Item {
	return Item{ID: x.ID, Version: x.Version, Fields: Fields{Name: x.Name, LocalizedName: x.LocalizedName, Title: x.Title, Summary: x.Summary, Location: x.Location, Image: image(x.Image), HighlightSkillIDs: x.HighlightSkillIDs, LinkIDs: x.LinkIDs}}
}
func (x Fields) entity(root s.Root) *domain.Profile {
	return &domain.Profile{Root: root, Name: x.Name, LocalizedName: x.LocalizedName, Title: x.Title, Summary: x.Summary, Location: x.Location, Image: x.Image.entity(), HighlightSkillIDs: x.HighlightSkillIDs, LinkIDs: x.LinkIDs}
}
