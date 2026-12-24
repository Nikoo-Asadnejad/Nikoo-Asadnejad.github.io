package postgres

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"gorm.io/gorm"
)

type ResumeRow struct {
	Base
	Summary       JSON[[]string]
	CVDocumentURL string
	CVPreviewURL  string
}

func (ResumeRow) TableName() string { return "resumes" }

func toResume(x *resume.Resume) ResumeRow {
	return ResumeRow{Base: base(x.Root), Summary: JSON[[]string]{x.Summary}, CVDocumentURL: x.CVDocumentURL, CVPreviewURL: x.CVPreviewURL}
}

func fromResume(m ResumeRow) *resume.Resume {
	return &resume.Resume{Root: root(m.Base), Summary: m.Summary.ValueData, CVDocumentURL: m.CVDocumentURL, CVPreviewURL: m.CVPreviewURL}
}

func (w Work) Resumes() resume.Repository {
	return resumeRepository{repository[resume.Resume, ResumeRow]{w.DB, toResume, fromResume, func(x *resume.Resume) error { return x.Validate() }, loadResume, saveResume, func(x *resume.Resume) s.ID { return x.ID }}}
}

type resumeRepository struct {
	repository[resume.Resume, ResumeRow]
}

func (r resumeRepository) Get(ctx context.Context) (*resume.Resume, error) {
	var m ResumeRow
	if e := r.db.WithContext(ctx).Select("id").First(&m).Error; e != nil {
		return nil, translate(e)
	}
	return r.GetByID(ctx, m.ID)
}

func loadResume(db *gorm.DB, x *resume.Resume, id s.ID) error {
	{
		rows, e := childrenRows[ExperienceRow](db, id)
		if e != nil {
			return e
		}
		x.Experiences = []resume.Experience{}
		for _, m := range rows {
			v := fromExperience(m)
			x.Experiences = append(x.Experiences, v)
		}
	}
	{
		rows, e := childrenRows[EducationRow](db, id)
		if e != nil {
			return e
		}
		x.Education = []resume.Education{}
		for _, m := range rows {
			v := fromEducation(m)
			x.Education = append(x.Education, v)
		}
	}
	{
		rows, e := childrenRows[CourseRow](db, id)
		if e != nil {
			return e
		}
		x.Courses = []resume.Course{}
		for _, m := range rows {
			v := fromCourse(m)
			x.Courses = append(x.Courses, v)
		}
	}
	{
		rows, e := childrenRows[LanguageRow](db, id)
		if e != nil {
			return e
		}
		x.Languages = []resume.Language{}
		for _, m := range rows {
			v := fromLanguage(m)
			x.Languages = append(x.Languages, v)
		}
	}
	{
		rows, e := childrenRows[SkillGroupRow](db, id)
		if e != nil {
			return e
		}
		x.SkillGroups = []resume.SkillGroup{}
		for _, m := range rows {
			v := fromSkillGroup(m)
			r, e := getMembers(db, "resume_skill_group_skills", m.ID)
			if e != nil {
				return e
			}
			v.SkillIDs = ids(r)
			x.SkillGroups = append(x.SkillGroups, v)
		}
	}
	var rows []ProjectMembership
	if e := db.Where("resume_id = ?", id).Order("position, project_id").Find(&rows).Error; e != nil {
		return e
	}
	x.ProjectIDs = []s.ID{}
	for _, m := range rows {
		x.ProjectIDs = append(x.ProjectIDs, m.ProjectID)
	}
	var e error
	x.LinkIDs, e = loadReferences(db, "resume_link_refs", id)
	if e != nil {
		return e
	}
	x.ContactIDs, e = loadReferences(db, "resume_contacts", id)
	return e
}

func saveResume(db *gorm.DB, x *resume.Resume, id s.ID) error {
	{
		rows := []ExperienceRow{}
		for _, v := range x.Experiences {
			rows = append(rows, toExperience(id, v))
		}
		if e := replaceChildren(db, id, rows); e != nil {
			return e
		}
	}
	{
		rows := []EducationRow{}
		for _, v := range x.Education {
			rows = append(rows, toEducation(id, v))
		}
		if e := replaceChildren(db, id, rows); e != nil {
			return e
		}
	}
	{
		rows := []CourseRow{}
		for _, v := range x.Courses {
			rows = append(rows, toCourse(id, v))
		}
		if e := replaceChildren(db, id, rows); e != nil {
			return e
		}
	}
	{
		rows := []LanguageRow{}
		for _, v := range x.Languages {
			rows = append(rows, toLanguage(id, v))
		}
		if e := replaceChildren(db, id, rows); e != nil {
			return e
		}
	}
	{
		rows := []SkillGroupRow{}
		for _, v := range x.SkillGroups {
			rows = append(rows, toSkillGroup(id, v))
		}
		if e := replaceChildren(db, id, rows); e != nil {
			return e
		}
		for _, g := range x.SkillGroups {
			if e := setMembers(db, "resume_skill_group_skills", g.ID, g.SkillIDs, nil); e != nil {
				return e
			}
		}
	}
	if e := saveReferences(db, "resume_link_refs", id, x.LinkIDs); e != nil {
		return e
	}
	if e := saveReferences(db, "resume_contacts", id, x.ContactIDs); e != nil {
		return e
	}
	if e := db.Where("resume_id = ?", id).Delete(&ProjectMembership{}).Error; e != nil {
		return e
	}
	rows := []ProjectMembership{}
	for n, v := range x.ProjectIDs {
		rows = append(rows, ProjectMembership{id, v, n})
	}
	if len(rows) > 0 {
		return db.Create(&rows).Error
	}
	return nil
}
