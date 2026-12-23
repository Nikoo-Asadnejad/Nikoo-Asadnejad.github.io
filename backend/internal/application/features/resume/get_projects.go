package resume

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project"
)

type GetProjectsReader interface {
	ResumeProjects(context.Context) ([]project.Project, error)
}
type GetProjectsHandler struct {
	Reader GetProjectsReader
	Cache  caching.Policy
}

func (h GetProjectsHandler) Handle(ctx context.Context) ([]project.Project, error) {
	return caching.Read(ctx, h.Cache, "resume-projects", false, h.Reader.ResumeProjects)
}
