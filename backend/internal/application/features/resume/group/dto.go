package group

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	Name         string `json:"name"`
	DisplayOrder int    `json:"displayOrder"`
	SkillIDs     []s.ID `json:"skillIds"`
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

func (x Fields) entity(id s.ID) domain.SkillGroup {
	return domain.SkillGroup{ID: id, Name: x.Name, DisplayOrder: x.DisplayOrder, SkillIDs: x.SkillIDs}
}
func FromEntity(x domain.SkillGroup) Item {
	return Item{ID: x.ID, Fields: Fields{Name: x.Name, DisplayOrder: x.DisplayOrder, SkillIDs: append([]s.ID{}, x.SkillIDs...)}}
}
