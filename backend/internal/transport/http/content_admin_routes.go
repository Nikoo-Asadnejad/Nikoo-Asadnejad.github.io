package httpapi

import (
	"context"
	"encoding/json"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	articleadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/article/admin"
	cheatsheetadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/cheatsheet/admin"
	inquiryadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/inquiry/admin"
	profileadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/profile/admin"
	projectadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project/admin"
	resumeadmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/admin"
	skilladmin "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/skill/admin"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/http"
)

type ContentAdminEndpoints struct {
	ProjectLifecycle    LifecycleEndpoints[projectadmin.Item]
	ArticleLifecycle    LifecycleEndpoints[articleadmin.Item]
	CheatSheetLifecycle LifecycleEndpoints[cheatsheetadmin.Item]
	Project             RootEndpoints[projectadmin.Fields, projectadmin.Item]
	Article             RootEndpoints[articleadmin.Fields, articleadmin.Item]
	CheatSheet          RootEndpoints[cheatsheetadmin.Fields, cheatsheetadmin.Item]
	Skill               RootEndpoints[skilladmin.Fields, skilladmin.Item]
	Profile             RootEndpoints[profileadmin.Fields, profileadmin.Item]
	ProfileCurrent      func(context.Context) (profileadmin.Item, error)
	Resume              RootEndpoints[resumeadmin.Fields, resumeadmin.Item]
	ResumeCurrent       func(context.Context) (resumeadmin.Item, error)
	Inquiry             RootEndpoints[inquiryadmin.Fields, inquiryadmin.Item]
}

func (e ContentAdminEndpoints) register(mux *http.ServeMux, prefix string) {
	e.ProjectLifecycle.register(mux, prefix+"/projects")
	e.ArticleLifecycle.register(mux, prefix+"/articles")
	e.CheatSheetLifecycle.register(mux, prefix+"/cheat-sheets")
	if e.Project.Create != nil {
		e.Project.register(mux, prefix+"/projects")
	}
	if e.Article.Create != nil {
		e.Article.register(mux, prefix+"/articles")
	}
	if e.CheatSheet.Create != nil {
		e.CheatSheet.register(mux, prefix+"/cheat-sheets")
	}
	if e.Skill.Create != nil {
		e.Skill.register(mux, prefix+"/skills")
	}
	if e.Profile.Create != nil {
		registerSingleton(mux, prefix+"/profile", e.Profile, e.ProfileCurrent)
	}
	if e.Resume.Create != nil {
		registerSingleton(mux, prefix+"/resume", e.Resume, e.ResumeCurrent)
	}
	if e.Inquiry.Create != nil {
		e.Inquiry.register(mux, prefix+"/inquirys")
	}
}
func registerSingleton[F, R any](mux *http.ServeMux, path string, e RootEndpoints[F, R], current func(context.Context) (R, error)) {
	mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		out, err := current(r.Context())
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		write(w, 200, out)
	})
	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		in, ok := decodeAdmin[F](w, r)
		if !ok {
			return
		}
		out, err := e.Create(r.Context(), in)
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		w.Header().Set("Location", path)
		write(w, 201, out)
	})
	mux.HandleFunc("PATCH "+path, func(w http.ResponseWriter, r *http.Request) {
		v, ok := expectedVersion(w, r)
		if !ok {
			return
		}
		in, ok := decodeAdmin[map[string]json.RawMessage](w, r)
		if !ok {
			return
		}
		existing, err := current(r.Context())
		if err != nil {
			report(w, r, err)
			return
		}
		out, err := e.Patch(r.Context(), e.ID(existing), in, v)
		if err != nil {
			report(w, r, err)
			return
		}
		versionHeader(w, e.Version(out))
		write(w, 200, out)
	})
	mux.HandleFunc("DELETE "+path, func(w http.ResponseWriter, r *http.Request) {
		v, ok := expectedVersion(w, r)
		if !ok {
			return
		}
		existing, err := current(r.Context())
		if err != nil {
			report(w, r, err)
			return
		}
		if err = e.Delete(r.Context(), e.ID(existing), v); err != nil {
			report(w, r, err)
			return
		}
		w.WriteHeader(204)
	})
}

type LifecycleEndpoints[R any] struct {
	Publish, Unpublish, Archive func(context.Context, s.ID, int64) (R, error)
	Reorder                     func(context.Context, []command.OrderChange) error
	Version                     func(R) int64
}

func (e LifecycleEndpoints[R]) register(mux *http.ServeMux, path string) {
	for action, fn := range map[string]func(context.Context, s.ID, int64) (R, error){"publish": e.Publish, "unpublish": e.Unpublish, "archive": e.Archive} {
		if fn == nil {
			continue
		}
		mux.HandleFunc("POST "+path+"/{id}/"+action, func(w http.ResponseWriter, r *http.Request) {
			v, ok := expectedVersion(w, r)
			if !ok {
				return
			}
			out, err := fn(r.Context(), s.ParseID(r.PathValue("id")), v)
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, e.Version(out))
			write(w, 200, out)
		})
	}
	if e.Reorder != nil {
		mux.HandleFunc("PUT "+path+"/order", func(w http.ResponseWriter, r *http.Request) {
			in, ok := decodeAdmin[[]command.OrderChange](w, r)
			if !ok {
				return
			}
			if err := e.Reorder(r.Context(), in); err != nil {
				report(w, r, err)
				return
			}
			w.WriteHeader(204)
		})
	}
}
