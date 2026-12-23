package postgres

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type ExperienceRow struct {
	ID                 s.ID `gorm:"type:uuid;primaryKey"`
	ResumeID           s.ID
	StartDate          s.Date
	EndDate            *s.Date
	CompanyName        string
	CompanyDescription string
	CompanyLogoURL     string
	CompanyURL         string
	JobTitle           string
	Achievements       JSON[[]string]
	DisplayOrder       int
}

func (ExperienceRow) TableName() string { return "resume_experiences" }

func toExperience(id s.ID, x resume.Experience) ExperienceRow {
	return ExperienceRow{ID: x.ID, ResumeID: id, StartDate: x.StartDate, EndDate: x.EndDate, CompanyName: x.CompanyName, CompanyDescription: x.CompanyDescription, CompanyLogoURL: x.CompanyLogoURL, CompanyURL: x.CompanyURL, JobTitle: x.JobTitle, Achievements: JSON[[]string]{x.Achievements}, DisplayOrder: x.DisplayOrder}
}

func fromExperience(m ExperienceRow) resume.Experience {
	return resume.Experience{ID: m.ID, StartDate: m.StartDate, EndDate: m.EndDate, CompanyName: m.CompanyName, CompanyDescription: m.CompanyDescription, CompanyLogoURL: m.CompanyLogoURL, CompanyURL: m.CompanyURL, JobTitle: m.JobTitle, Achievements: m.Achievements.ValueData, DisplayOrder: m.DisplayOrder}
}

type EducationRow struct {
	ID              s.ID `gorm:"type:uuid;primaryKey"`
	ResumeID        s.ID
	StartDate       s.Date
	EndDate         *s.Date
	InstitutionName string
	FieldOfStudy    string
	DegreeLevel     string
	DisplayOrder    int
}

func (EducationRow) TableName() string { return "resume_education" }

func toEducation(id s.ID, x resume.Education) EducationRow {
	return EducationRow{ID: x.ID, ResumeID: id, StartDate: x.StartDate, EndDate: x.EndDate, InstitutionName: x.InstitutionName, FieldOfStudy: x.FieldOfStudy, DegreeLevel: x.DegreeLevel, DisplayOrder: x.DisplayOrder}
}

func fromEducation(m EducationRow) resume.Education {
	return resume.Education{ID: m.ID, StartDate: m.StartDate, EndDate: m.EndDate, InstitutionName: m.InstitutionName, FieldOfStudy: m.FieldOfStudy, DegreeLevel: m.DegreeLevel, DisplayOrder: m.DisplayOrder}
}

type CourseRow struct {
	ID                     s.ID `gorm:"type:uuid;primaryKey"`
	ResumeID               s.ID
	Title                  string
	ProviderName           string
	DurationHours          *int
	IssuedOn               *s.Date
	Topics                 string
	CredentialKind         string
	CertificateImageURL    string
	CertificateDocumentURL string
	CredentialURL          string
	DisplayOrder           int
}

func (CourseRow) TableName() string { return "resume_courses" }

func toCourse(id s.ID, x resume.Course) CourseRow {
	return CourseRow{ID: x.ID, ResumeID: id, Title: x.Title, ProviderName: x.ProviderName, DurationHours: x.DurationHours, IssuedOn: x.IssuedOn, Topics: x.Topics, CredentialKind: x.CredentialKind, CertificateImageURL: x.CertificateImageURL, CertificateDocumentURL: x.CertificateDocumentURL, CredentialURL: x.CredentialURL, DisplayOrder: x.DisplayOrder}
}

func fromCourse(m CourseRow) resume.Course {
	return resume.Course{ID: m.ID, Title: m.Title, ProviderName: m.ProviderName, DurationHours: m.DurationHours, IssuedOn: m.IssuedOn, Topics: m.Topics, CredentialKind: m.CredentialKind, CertificateImageURL: m.CertificateImageURL, CertificateDocumentURL: m.CertificateDocumentURL, CredentialURL: m.CredentialURL, DisplayOrder: m.DisplayOrder}
}

type LinkRow struct {
	ID           s.ID `gorm:"type:uuid;primaryKey"`
	ResumeID     s.ID
	Title        string
	URL          string
	LogoURL      string
	IconKey      string
	DisplayOrder int
}

func (LinkRow) TableName() string { return "resume_links" }

func toLink(id s.ID, x resume.Link) LinkRow {
	return LinkRow{ID: x.ID, ResumeID: id, Title: x.Title, URL: x.URL, LogoURL: x.LogoURL, IconKey: x.IconKey, DisplayOrder: x.DisplayOrder}
}

func fromLink(m LinkRow) resume.Link {
	return resume.Link{ID: m.ID, Title: m.Title, URL: m.URL, LogoURL: m.LogoURL, IconKey: m.IconKey, DisplayOrder: m.DisplayOrder}
}

type LanguageRow struct {
	ID           s.ID `gorm:"type:uuid;primaryKey"`
	ResumeID     s.ID
	Name         string
	Proficiency  string
	DisplayOrder int
}

func (LanguageRow) TableName() string { return "resume_languages" }

func toLanguage(id s.ID, x resume.Language) LanguageRow {
	return LanguageRow{ID: x.ID, ResumeID: id, Name: x.Name, Proficiency: x.Proficiency, DisplayOrder: x.DisplayOrder}
}

func fromLanguage(m LanguageRow) resume.Language {
	return resume.Language{ID: m.ID, Name: m.Name, Proficiency: m.Proficiency, DisplayOrder: m.DisplayOrder}
}

type SkillGroupRow struct {
	ID           s.ID `gorm:"type:uuid;primaryKey"`
	ResumeID     s.ID
	Name         string
	DisplayOrder int
}

func (SkillGroupRow) TableName() string { return "resume_skill_groups" }

func toSkillGroup(id s.ID, x resume.SkillGroup) SkillGroupRow {
	return SkillGroupRow{ID: x.ID, ResumeID: id, Name: x.Name, DisplayOrder: x.DisplayOrder}
}

func fromSkillGroup(m SkillGroupRow) resume.SkillGroup {
	return resume.SkillGroup{ID: m.ID, Name: m.Name, DisplayOrder: m.DisplayOrder}
}
