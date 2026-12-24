package main

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/caching"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/article"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/cheatsheet"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/health"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/inquiry"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/profile"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	httpapi "github.com/Nikoo-Asadnejad/portfolio/backend/internal/transport/http"
	"time"
)

type databaseProbe interface{ PingContext(context.Context) error }

func routes(reader postgres.Reader, store ports.UnitOfWork, cache ports.Cache, db databaseProbe, ttl time.Duration) httpapi.Config {
	policy := caching.Policy{Store: cache, TTL: ttl}
	return httpapi.Config{
		Focused:        focusedEndpoints(store),
		Identity:       identityEndpoints(reader, store),
		ResumeSections: resumeSections(store),
		ContentAdmin:   contentAdmin(reader, store),
		Admin:          adminEndpoints(reader, store),
		Profile: httpapi.ProfileEndpoints{
			Links:      (profile.GetLinksHandler{Reader: reader, Cache: policy}).Handle,
			Get:        (profile.GetProfileHandler{Reader: reader, Cache: policy}).Handle,
			Image:      (profile.GetImageHandler{Reader: reader, Cache: policy}).Handle,
			Highlights: (profile.GetHighlightsHandler{Reader: reader, Cache: policy}).Handle,
		},
		Project: httpapi.ProjectEndpoints{
			List:     (project.ListProjectsHandler{Reader: reader, Cache: policy}).Handle,
			Featured: (project.ListFeaturedHandler{Reader: reader, Cache: policy}).Handle,
			Get:      (project.GetProjectHandler{Reader: reader, Cache: policy}).Handle,
		},
		Article: httpapi.ArticleEndpoints{
			List:     (article.ListArticlesHandler{Reader: reader, Cache: policy}).Handle,
			Featured: (article.ListFeaturedHandler{Reader: reader, Cache: policy}).Handle,
			Get:      (article.GetArticleHandler{Reader: reader, Cache: policy}).Handle,
		},
		CheatSheet: httpapi.CheatSheetEndpoints{
			List: (cheatsheet.ListCheatSheetsHandler{Reader: reader, Cache: policy}).Handle,
			Get:  (cheatsheet.GetCheatSheetHandler{Reader: reader, Cache: policy}).Handle,
		},
		Resume: httpapi.ResumeEndpoints{
			Contacts:     (resume.GetContactsHandler{Reader: reader, Cache: policy}).Handle,
			Summary:      (resume.GetSummaryHandler{Reader: reader, Cache: policy}).Handle,
			Experiences:  (resume.GetExperiencesHandler{Reader: reader, Cache: policy}).Handle,
			Education:    (resume.GetEducationHandler{Reader: reader, Cache: policy}).Handle,
			Skills:       (resume.GetSkillsHandler{Reader: reader, Cache: policy}).Handle,
			Languages:    (resume.GetLanguagesHandler{Reader: reader, Cache: policy}).Handle,
			Projects:     (resume.GetProjectsHandler{Reader: reader, Cache: policy}).Handle,
			Certificates: (resume.GetCertificatesHandler{Reader: reader, Cache: policy}).Handle,
			Links:        (resume.GetLinksHandler{Reader: reader, Cache: policy}).Handle,
			CV:           (resume.GetCVHandler{Reader: reader, Cache: policy}).Handle,
		},
		SubmitInquiry: (inquiry.SubmitHandler{UOW: store}).Handle,
		Ready:         (health.ReadyHandler{DatabasePing: db.PingContext, CachePing: cache.Ping}).Handle,
	}
}
