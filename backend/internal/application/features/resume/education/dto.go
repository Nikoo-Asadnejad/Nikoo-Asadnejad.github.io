package education

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	StartDate       s.Date  `json:"startDate"`
	EndDate         *s.Date `json:"endDate"`
	InstitutionName string  `json:"institutionName"`
	FieldOfStudy    string  `json:"fieldOfStudy"`
	DegreeLevel     string  `json:"degreeLevel"`
	DisplayOrder    int     `json:"displayOrder"`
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

func (x Fields) entity(id s.ID) domain.Education {
	return domain.Education{ID: id, StartDate: x.StartDate, EndDate: x.EndDate, InstitutionName: x.InstitutionName, FieldOfStudy: x.FieldOfStudy, DegreeLevel: x.DegreeLevel, DisplayOrder: x.DisplayOrder}
}
func dto(x domain.Education) Item {
	return Item{ID: x.ID, Fields: Fields{StartDate: x.StartDate, EndDate: x.EndDate, InstitutionName: x.InstitutionName, FieldOfStudy: x.FieldOfStudy, DegreeLevel: x.DegreeLevel, DisplayOrder: x.DisplayOrder}}
}

func FromEntity(x domain.Education) Item { return dto(x) }
