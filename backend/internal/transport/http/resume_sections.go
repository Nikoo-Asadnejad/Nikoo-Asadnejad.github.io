package httpapi

import (
	"context"
	cv "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/sections/cv"
	projects "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/sections/projects"
	skills "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/sections/skills"
	summary "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/sections/summary"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"net/http"
)

type ResumeSectionEndpoints struct {
	GetSummary                                                  func(context.Context) (summary.Result, error)
	GetProjects                                                 func(context.Context) (projects.Result, error)
	GetSkills                                                   func(context.Context) (skills.Result, error)
	GetCV                                                       func(context.Context) (cv.Result, error)
	Summary                                                     func(context.Context, summary.Input, int64) (int64, error)
	Projects                                                    func(context.Context, projects.Input, int64) (int64, error)
	Skills                                                      func(context.Context, skills.Input, int64) (int64, error)
	CV                                                          func(context.Context, cv.Input, int64) (int64, error)
	ExperienceOrder, EducationOrder, LanguageOrder, CourseOrder func(context.Context, []s.ID, int64) (int64, error)
}

func (e ResumeSectionEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.GetSummary != nil {
		mux.HandleFunc("GET "+prefix+"/resume/summary", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.GetSummary(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.ResumeVersion)
			write(w, 200, out)
		})
	}
	if e.GetProjects != nil {
		mux.HandleFunc("GET "+prefix+"/resume/projects", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.GetProjects(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.ResumeVersion)
			write(w, 200, out)
		})
	}
	if e.GetSkills != nil {
		mux.HandleFunc("GET "+prefix+"/resume/skills", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.GetSkills(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.ResumeVersion)
			write(w, 200, out)
		})
	}
	if e.GetCV != nil {
		mux.HandleFunc("GET "+prefix+"/resume/cv", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.GetCV(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.ResumeVersion)
			write(w, 200, out)
		})
	}
	if e.Summary != nil {
		mux.HandleFunc("PUT "+prefix+"/resume/summary", referencePatch(e.Summary))
	}
	if e.Projects != nil {
		mux.HandleFunc("PUT "+prefix+"/resume/projects", referencePatch(e.Projects))
	}
	if e.Skills != nil {
		mux.HandleFunc("PUT "+prefix+"/resume/skills", referencePatch(e.Skills))
	}
	if e.CV != nil {
		mux.HandleFunc("PUT "+prefix+"/resume/cv", referencePatch(e.CV))
		mux.HandleFunc("DELETE "+prefix+"/resume/cv", func(w http.ResponseWriter, r *http.Request) {
			v, ok := expectedVersion(w, r)
			if !ok {
				return
			}
			next, err := e.CV(r.Context(), cv.Input{}, v)
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, next)
			w.WriteHeader(204)
		})
	}
	for name, fn := range map[string]func(context.Context, []s.ID, int64) (int64, error){"experiences": e.ExperienceOrder, "education": e.EducationOrder, "languages": e.LanguageOrder, "courses": e.CourseOrder} {
		if fn != nil {
			mux.HandleFunc("PUT "+prefix+"/resume/"+name+"/order", referencePatch(fn))
		}
	}
}
