package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
)

type Experience struct {
	ID             string   `json:"id"`
	StartDate      string   `json:"startDate"`
	EndDate        *string  `json:"endDate"`
	Company        string   `json:"company"`
	CompanyLogo    string   `json:"companyLogo"`
	CompanyURL     string   `json:"companyUrl,omitempty"`
	CompanySummary string   `json:"companySummary,omitempty"`
	Role           string   `json:"role"`
	Period         string   `json:"period"`
	Duration       string   `json:"duration"`
	Achievements   []string `json:"achievements"`
	DisplayOrder   int      `json:"displayOrder"`
}
type GetExperiencesReader interface {
	Experiences(context.Context) ([]Experience, error)
}
type GetExperiencesHandler struct {
	Reader GetExperiencesReader
	Cache  caching.Policy
}

func (h GetExperiencesHandler) Handle(ctx context.Context) ([]Experience, error) {
	return caching.Read(ctx, h.Cache, "experiences", false, h.Reader.Experiences)
}
