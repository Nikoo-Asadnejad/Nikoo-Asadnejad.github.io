package language

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	Name         string `json:"name"`
	Proficiency  string `json:"proficiency"`
	DisplayOrder int    `json:"displayOrder"`
}
type Item struct {
	ID s.ID `json:"id"`
	Fields
}
type Result struct {
	ResumeVersion int64 `json:"resumeVersion"`
	Item          Item  `json:"item"`
}
type ListResult struct {
	ResumeVersion int64  `json:"resumeVersion"`
	Items         []Item `json:"items"`
}

func (x Fields) entity(id s.ID) domain.Language {
	return domain.Language{ID: id, Name: x.Name, Proficiency: x.Proficiency, DisplayOrder: x.DisplayOrder}
}
func dto(x domain.Language) Item {
	return Item{ID: x.ID, Fields: Fields{Name: x.Name, Proficiency: x.Proficiency, DisplayOrder: x.DisplayOrder}}
}

func FromEntity(x domain.Language) Item { return dto(x) }
