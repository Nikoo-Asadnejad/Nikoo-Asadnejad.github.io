package experience

import (
	domain "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Fields struct {
	StartDate          s.Date   `json:"startDate"`
	EndDate            *s.Date  `json:"endDate"`
	CompanyName        string   `json:"companyName"`
	CompanyDescription string   `json:"companyDescription"`
	CompanyLogoURL     string   `json:"companyLogoUrl"`
	CompanyURL         string   `json:"companyUrl"`
	JobTitle           string   `json:"jobTitle"`
	Achievements       []string `json:"achievements"`
	DisplayOrder       int      `json:"displayOrder"`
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

func (x Fields) entity(id s.ID) domain.Experience {
	return domain.Experience{ID: id, StartDate: x.StartDate, EndDate: x.EndDate, CompanyName: x.CompanyName, CompanyDescription: x.CompanyDescription, CompanyLogoURL: x.CompanyLogoURL, CompanyURL: x.CompanyURL, JobTitle: x.JobTitle, Achievements: x.Achievements, DisplayOrder: x.DisplayOrder}
}
func dto(x domain.Experience) Item {
	return Item{ID: x.ID, Fields: Fields{StartDate: x.StartDate, EndDate: x.EndDate, CompanyName: x.CompanyName, CompanyDescription: x.CompanyDescription, CompanyLogoURL: x.CompanyLogoURL, CompanyURL: x.CompanyURL, JobTitle: x.JobTitle, Achievements: x.Achievements, DisplayOrder: x.DisplayOrder}}
}

func FromEntity(x domain.Experience) Item { return dto(x) }
