package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
)

type Education struct {
	ID           string  `json:"id"`
	StartDate    string  `json:"startDate"`
	EndDate      *string `json:"endDate"`
	Institution  string  `json:"institution"`
	FieldOfStudy string  `json:"fieldOfStudy"`
	DegreeLevel  string  `json:"degreeLevel"`
	Degree       string  `json:"degree"`
	Period       string  `json:"period"`
	DisplayOrder int     `json:"displayOrder"`
}
type GetEducationReader interface {
	Education(context.Context) ([]Education, error)
}
type GetEducationHandler struct {
	Reader GetEducationReader
	Cache  caching.Policy
}

func (h GetEducationHandler) Handle(ctx context.Context) ([]Education, error) {
	return caching.Read(ctx, h.Cache, "education", false, h.Reader.Education)
}
