package main

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/course"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/education"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/experience"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/language"
	cv "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/sections/cv"
	projects "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/sections/projects"
	skills "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/sections/skills"
	summary "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/sections/summary"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	httpapi "github.com/Nikoo-Asadnejad/portfolio/backend/internal/transport/http"
)

func resumeSections(store ports.UnitOfWork) httpapi.ResumeSectionEndpoints {
	t := command.Transaction{UOW: store}
	return httpapi.ResumeSectionEndpoints{GetSummary: (summary.GetHandler{UOW: store}).Handle, GetProjects: (projects.GetHandler{UOW: store}).Handle, GetSkills: (skills.GetHandler{UOW: store}).Handle, GetCV: (cv.GetHandler{UOW: store}).Handle, Summary: (summary.ReplaceHandler{Transaction: t}).Handle, Projects: (projects.ReplaceHandler{Transaction: t}).Handle, Skills: (skills.ReplaceHandler{Transaction: t}).Handle, CV: (cv.ReplaceHandler{Transaction: t}).Handle, ExperienceOrder: (experience.ReorderHandler{Transaction: t}).Handle, EducationOrder: (education.ReorderHandler{Transaction: t}).Handle, LanguageOrder: (language.ReorderHandler{Transaction: t}).Handle, CourseOrder: (course.ReorderHandler{Transaction: t}).Handle}
}
