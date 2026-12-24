package main

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	articleadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/article/admin"
	cheatsheetadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/cheatsheet/admin"
	inquiryadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/inquiry/admin"
	profileadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/profile/admin"
	projectadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project/admin"
	resumeadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/admin"
	skilladmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/skill/admin"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	httpapi "github.com/Nikoo-Asadnejad/portfolio/backend/internal/transport/http"
)

func contentAdmin(reader postgres.Reader, store ports.UnitOfWork) httpapi.ContentAdminEndpoints {
	t := command.Transaction{UOW: store}
	return httpapi.ContentAdminEndpoints{
		ProjectLifecycle:    httpapi.LifecycleEndpoints[projectadmin.Item]{Publish: (projectadmin.PublishHandler{Transaction: t}).Handle, Unpublish: (projectadmin.UnpublishHandler{Transaction: t}).Handle, Archive: (projectadmin.ArchiveHandler{Transaction: t}).Handle, Reorder: (projectadmin.ReorderHandler{Transaction: t}).Handle, Version: func(x projectadmin.Item) int64 { return x.Version }},
		ArticleLifecycle:    httpapi.LifecycleEndpoints[articleadmin.Item]{Publish: (articleadmin.PublishHandler{Transaction: t}).Handle, Unpublish: (articleadmin.UnpublishHandler{Transaction: t}).Handle, Archive: (articleadmin.ArchiveHandler{Transaction: t}).Handle, Reorder: (articleadmin.ReorderHandler{Transaction: t}).Handle, Version: func(x articleadmin.Item) int64 { return x.Version }},
		CheatSheetLifecycle: httpapi.LifecycleEndpoints[cheatsheetadmin.Item]{Publish: (cheatsheetadmin.PublishHandler{Transaction: t}).Handle, Unpublish: (cheatsheetadmin.UnpublishHandler{Transaction: t}).Handle, Archive: (cheatsheetadmin.ArchiveHandler{Transaction: t}).Handle, Reorder: (cheatsheetadmin.ReorderHandler{Transaction: t}).Handle, Version: func(x cheatsheetadmin.Item) int64 { return x.Version }},

		Project:        httpapi.RootEndpoints[projectadmin.Fields, projectadmin.Item]{Create: (projectadmin.CreateHandler{Transaction: t}).Handle, Get: (projectadmin.GetHandler{UOW: store}).Handle, Update: (projectadmin.UpdateHandler{Transaction: t}).Handle, Patch: (projectadmin.PatchHandler{Transaction: t}).Handle, Delete: (projectadmin.DeleteHandler{Transaction: t}).Handle, List: (projectadmin.ListHandler{Reader: reader}).Handle, ID: func(x projectadmin.Item) s.ID { return x.ID }, Version: func(x projectadmin.Item) int64 { return x.Version }},
		Article:        httpapi.RootEndpoints[articleadmin.Fields, articleadmin.Item]{Create: (articleadmin.CreateHandler{Transaction: t}).Handle, Get: (articleadmin.GetHandler{UOW: store}).Handle, Update: (articleadmin.UpdateHandler{Transaction: t}).Handle, Patch: (articleadmin.PatchHandler{Transaction: t}).Handle, Delete: (articleadmin.DeleteHandler{Transaction: t}).Handle, List: (articleadmin.ListHandler{Reader: reader}).Handle, ID: func(x articleadmin.Item) s.ID { return x.ID }, Version: func(x articleadmin.Item) int64 { return x.Version }},
		CheatSheet:     httpapi.RootEndpoints[cheatsheetadmin.Fields, cheatsheetadmin.Item]{Create: (cheatsheetadmin.CreateHandler{Transaction: t}).Handle, Get: (cheatsheetadmin.GetHandler{UOW: store}).Handle, Update: (cheatsheetadmin.UpdateHandler{Transaction: t}).Handle, Patch: (cheatsheetadmin.PatchHandler{Transaction: t}).Handle, Delete: (cheatsheetadmin.DeleteHandler{Transaction: t}).Handle, List: (cheatsheetadmin.ListHandler{Reader: reader}).Handle, ID: func(x cheatsheetadmin.Item) s.ID { return x.ID }, Version: func(x cheatsheetadmin.Item) int64 { return x.Version }},
		Skill:          httpapi.RootEndpoints[skilladmin.Fields, skilladmin.Item]{Create: (skilladmin.CreateHandler{Transaction: t}).Handle, Get: (skilladmin.GetHandler{UOW: store}).Handle, Update: (skilladmin.UpdateHandler{Transaction: t}).Handle, Patch: (skilladmin.PatchHandler{Transaction: t}).Handle, Delete: (skilladmin.DeleteHandler{Transaction: t}).Handle, List: (skilladmin.ListHandler{Reader: reader}).Handle, ID: func(x skilladmin.Item) s.ID { return x.ID }, Version: func(x skilladmin.Item) int64 { return x.Version }},
		Profile:        httpapi.RootEndpoints[profileadmin.Fields, profileadmin.Item]{Create: (profileadmin.CreateHandler{Transaction: t}).Handle, Get: (profileadmin.GetHandler{UOW: store}).Handle, Update: (profileadmin.UpdateHandler{Transaction: t}).Handle, Patch: (profileadmin.PatchHandler{Transaction: t}).Handle, Delete: (profileadmin.DeleteHandler{Transaction: t}).Handle, ID: func(x profileadmin.Item) s.ID { return x.ID }, Version: func(x profileadmin.Item) int64 { return x.Version }},
		ProfileCurrent: (profileadmin.GetHandler{UOW: store}).Current,
		Resume:         httpapi.RootEndpoints[resumeadmin.Fields, resumeadmin.Item]{Create: (resumeadmin.CreateHandler{Transaction: t}).Handle, Get: (resumeadmin.GetHandler{UOW: store}).Handle, Update: (resumeadmin.UpdateHandler{Transaction: t}).Handle, Patch: (resumeadmin.PatchHandler{Transaction: t}).Handle, Delete: (resumeadmin.DeleteHandler{Transaction: t}).Handle, ID: func(x resumeadmin.Item) s.ID { return x.ID }, Version: func(x resumeadmin.Item) int64 { return x.Version }},
		ResumeCurrent:  (resumeadmin.GetHandler{UOW: store}).Current,
		Inquiry:        httpapi.RootEndpoints[inquiryadmin.Fields, inquiryadmin.Item]{Create: (inquiryadmin.CreateHandler{Transaction: t}).Handle, Get: (inquiryadmin.GetHandler{UOW: store}).Handle, Update: (inquiryadmin.UpdateHandler{Transaction: t}).Handle, Patch: (inquiryadmin.PatchHandler{Transaction: t}).Handle, Delete: (inquiryadmin.DeleteHandler{Transaction: t}).Handle, List: (inquiryadmin.ListHandler{Reader: reader}).Handle, ID: func(x inquiryadmin.Item) s.ID { return x.ID }, Version: func(x inquiryadmin.Item) int64 { return x.Version }},
	}
}
