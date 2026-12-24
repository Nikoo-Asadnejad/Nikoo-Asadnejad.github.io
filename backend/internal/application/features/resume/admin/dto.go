package admin

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	Summary       []string `json:"summary"`
	CVDocumentURL string   `json:"cvDocumentUrl"`
	CVPreviewURL  string   `json:"cvPreviewUrl"`
}
type Item struct {
	ID      s.ID  `json:"id"`
	Version int64 `json:"version"`
	Fields
}

func FromEntity(x *domain.Resume) Item {
	return Item{ID: x.ID, Version: x.Version, Fields: Fields{Summary: x.Summary, CVDocumentURL: x.CVDocumentURL, CVPreviewURL: x.CVPreviewURL}}
}
func (x Fields) entity(root s.Root) *domain.Resume {
	return &domain.Resume{Root: root, Summary: x.Summary, CVDocumentURL: x.CVDocumentURL, CVPreviewURL: x.CVPreviewURL}
}
