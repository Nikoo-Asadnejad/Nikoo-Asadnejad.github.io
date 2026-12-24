package httpapi

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/contact"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/link"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/profile"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/course"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/education"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/experience"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/language"
	"net/http"
)

type AdminEndpoints struct {
	GetProfileLinks func(context.Context) (profile.LinkReferences, error)
	Experiences     ChildEndpoints[experience.Fields, experience.Result, experience.ListResult]
	Education       ChildEndpoints[education.Fields, education.Result, education.ListResult]
	Languages       ChildEndpoints[language.Fields, language.Result, language.ListResult]
	Courses         ChildEndpoints[course.Fields, course.Result, course.ListResult]
	Contacts        RootEndpoints[contact.Fields, contact.Item]
	Links           RootEndpoints[link.Fields, link.Item]
	References      func(context.Context) (resume.References, error)
	PatchContacts   func(context.Context, resume.PatchContactsCommand, int64) (int64, error)
	PatchSkills     func(context.Context, resume.PatchSkillsCommand, int64) (int64, error)
	PatchLinks      func(context.Context, resume.PatchLinksCommand, int64) (int64, error)
	ProfileLinks    func(context.Context, profile.PatchLinksCommand, int64) (int64, error)
}

func (e AdminEndpoints) register(mux *http.ServeMux, prefix string) {
	if e.Experiences.Create != nil {
		e.Experiences.register(mux, prefix+"/resume/experiences")
	}
	if e.Education.Create != nil {
		e.Education.register(mux, prefix+"/resume/education")
	}
	if e.Languages.Create != nil {
		e.Languages.register(mux, prefix+"/resume/languages")
	}
	if e.Courses.Create != nil {
		e.Courses.register(mux, prefix+"/resume/courses")
	}
	if e.Contacts.Create != nil {
		e.Contacts.register(mux, prefix+"/contacts")
	}
	if e.Links.Create != nil {
		e.Links.register(mux, prefix+"/links")
	}
	if e.References != nil {
		mux.HandleFunc("GET "+prefix+"/resume/references", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.References(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.ResumeVersion)
			write(w, 200, out)
		})
	}
	if e.PatchContacts != nil {
		mux.HandleFunc("PATCH "+prefix+"/resume/contacts", referencePatch(e.PatchContacts))
	}
	if e.PatchSkills != nil {
		mux.HandleFunc("PATCH "+prefix+"/resume/skills", referencePatch(e.PatchSkills))
	}
	if e.PatchLinks != nil {
		mux.HandleFunc("PATCH "+prefix+"/resume/links", referencePatch(e.PatchLinks))
	}
	if e.GetProfileLinks != nil {
		mux.HandleFunc("GET "+prefix+"/profile/links", func(w http.ResponseWriter, r *http.Request) {
			out, err := e.GetProfileLinks(r.Context())
			if err != nil {
				report(w, r, err)
				return
			}
			versionHeader(w, out.Version)
			write(w, 200, out)
		})
	}
	if e.ProfileLinks != nil {
		mux.HandleFunc("PATCH "+prefix+"/profile/links", referencePatch(e.ProfileLinks))
	}
}
