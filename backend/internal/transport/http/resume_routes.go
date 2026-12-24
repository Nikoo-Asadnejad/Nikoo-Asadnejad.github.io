package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/project"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	"net/http"
)

type ResumeEndpoints struct {
	Contacts     func(context.Context) ([]resume.Contact, error)
	Summary      func(context.Context) ([]string, error)
	Experiences  func(context.Context) ([]resume.Experience, error)
	Education    func(context.Context) ([]resume.Education, error)
	Skills       func(context.Context) ([]resume.SkillGroup, error)
	Languages    func(context.Context) ([]resume.Language, error)
	Projects     func(context.Context) ([]project.Project, error)
	Certificates func(context.Context) ([]resume.Course, error)
	Links        func(context.Context) ([]resume.Link, error)
	CV           func(context.Context) (resume.CV, error)
}

func (e ResumeEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.Contacts != nil {
		mux.HandleFunc("GET "+prefix+"/resume/contacts", get(e.Contacts))
	}
	if e.Summary != nil {
		mux.HandleFunc("GET "+prefix+"/resume/summary", get(e.Summary))
	}
	if e.Experiences != nil {
		mux.HandleFunc("GET "+prefix+"/resume/experiences", get(e.Experiences))
	}
	if e.Education != nil {
		mux.HandleFunc("GET "+prefix+"/resume/education", get(e.Education))
	}
	if e.Skills != nil {
		mux.HandleFunc("GET "+prefix+"/resume/skills", get(e.Skills))
	}
	if e.Languages != nil {
		mux.HandleFunc("GET "+prefix+"/resume/languages", get(e.Languages))
	}
	if e.Projects != nil {
		mux.HandleFunc("GET "+prefix+"/resume/projects", get(e.Projects))
	}
	if e.Certificates != nil {
		mux.HandleFunc("GET "+prefix+"/resume/certificates", get(e.Certificates))
	}
	if e.Links != nil {
		mux.HandleFunc("GET "+prefix+"/resume/links", get(e.Links))
	}
	if e.CV != nil {
		mux.HandleFunc("GET "+prefix+"/resume/cv", get(e.CV))
	}
}
