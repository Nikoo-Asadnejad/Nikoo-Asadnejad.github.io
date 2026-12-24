package profile

import s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"

type ImageFields struct {
	URL     string `json:"url"`
	AltText string `json:"altText"`
	Width   *int   `json:"width"`
	Height  *int   `json:"height"`
}
type Sections struct {
	Version           int64       `json:"version"`
	Image             ImageFields `json:"image"`
	HighlightSkillIDs []s.ID      `json:"highlightSkillIds"`
}
