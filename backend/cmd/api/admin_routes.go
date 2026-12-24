package main

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/contact"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/link"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/profile"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/course"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/education"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/experience"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/language"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/infrastructure/persistence/postgres"
	httpapi "github.com/Nikoo-Asadnejad/portfolio/backend/internal/transport/http"
)

func adminEndpoints(reader postgres.Reader, store ports.UnitOfWork) httpapi.AdminEndpoints {
	t := command.Transaction{UOW: store}
	return httpapi.AdminEndpoints{
		GetProfileLinks: (profile.GetLinkReferencesHandler{UOW: store}).Handle,
		Experiences:     httpapi.ChildEndpoints[experience.Fields, experience.Result, experience.ListResult]{Create: (experience.CreateHandler{Transaction: t}).Handle, Get: (experience.GetHandler{Reader: reader}).Handle, List: (experience.ListHandler{Reader: reader}).Handle, Update: (experience.UpdateHandler{Transaction: t}).Handle, Patch: (experience.PatchHandler{Transaction: t}).Handle, Delete: (experience.DeleteHandler{Transaction: t}).Handle, Version: func(x experience.Result) int64 { return x.ResumeVersion }, ListVersion: func(x experience.ListResult) int64 { return x.ResumeVersion }, ID: func(x experience.Result) s.ID { return x.Item.ID }},
		Education:       httpapi.ChildEndpoints[education.Fields, education.Result, education.ListResult]{Create: (education.CreateHandler{Transaction: t}).Handle, Get: (education.GetHandler{Reader: reader}).Handle, List: (education.ListHandler{Reader: reader}).Handle, Update: (education.UpdateHandler{Transaction: t}).Handle, Patch: (education.PatchHandler{Transaction: t}).Handle, Delete: (education.DeleteHandler{Transaction: t}).Handle, Version: func(x education.Result) int64 { return x.ResumeVersion }, ListVersion: func(x education.ListResult) int64 { return x.ResumeVersion }, ID: func(x education.Result) s.ID { return x.Item.ID }},
		Languages:       httpapi.ChildEndpoints[language.Fields, language.Result, language.ListResult]{Create: (language.CreateHandler{Transaction: t}).Handle, Get: (language.GetHandler{Reader: reader}).Handle, List: (language.ListHandler{Reader: reader}).Handle, Update: (language.UpdateHandler{Transaction: t}).Handle, Patch: (language.PatchHandler{Transaction: t}).Handle, Delete: (language.DeleteHandler{Transaction: t}).Handle, Version: func(x language.Result) int64 { return x.ResumeVersion }, ListVersion: func(x language.ListResult) int64 { return x.ResumeVersion }, ID: func(x language.Result) s.ID { return x.Item.ID }},
		Courses:         httpapi.ChildEndpoints[course.Fields, course.Result, course.ListResult]{Create: (course.CreateHandler{Transaction: t}).Handle, Get: (course.GetHandler{Reader: reader}).Handle, List: (course.ListHandler{Reader: reader}).Handle, Update: (course.UpdateHandler{Transaction: t}).Handle, Patch: (course.PatchHandler{Transaction: t}).Handle, Delete: (course.DeleteHandler{Transaction: t}).Handle, Version: func(x course.Result) int64 { return x.ResumeVersion }, ListVersion: func(x course.ListResult) int64 { return x.ResumeVersion }, ID: func(x course.Result) s.ID { return x.Item.ID }},
		Contacts:        httpapi.RootEndpoints[contact.Fields, contact.Item]{Create: (contact.CreateHandler{Transaction: t}).Handle, Get: (contact.GetHandler{UOW: store}).Handle, List: (contact.ListHandler{Reader: reader}).Handle, Update: (contact.UpdateHandler{Transaction: t}).Handle, Patch: (contact.PatchHandler{Transaction: t}).Handle, Delete: (contact.DeleteHandler{Transaction: t}).Handle, Version: func(x contact.Item) int64 { return x.Version }, ID: func(x contact.Item) s.ID { return x.ID }},
		Links:           httpapi.RootEndpoints[link.Fields, link.Item]{Create: (link.CreateHandler{Transaction: t}).Handle, Get: (link.GetHandler{UOW: store}).Handle, List: (link.ListHandler{Reader: reader}).Handle, Update: (link.UpdateHandler{Transaction: t}).Handle, Patch: (link.PatchHandler{Transaction: t}).Handle, Delete: (link.DeleteHandler{Transaction: t}).Handle, Version: func(x link.Item) int64 { return x.Version }, ID: func(x link.Item) s.ID { return x.ID }},
		References:      (resume.GetReferencesHandler{UOW: store}).Handle, PatchContacts: (resume.PatchContactsHandler{Transaction: t}).Handle, PatchSkills: (resume.PatchSkillsHandler{Transaction: t}).Handle, PatchLinks: (resume.PatchLinksHandler{Transaction: t}).Handle, ProfileLinks: (profile.PatchLinksHandler{Transaction: t}).Handle}
}
