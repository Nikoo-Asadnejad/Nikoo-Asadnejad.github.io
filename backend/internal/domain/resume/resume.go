package resume

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

type Experience struct {
	ID                                                                    s.ID
	StartDate                                                             s.Date
	EndDate                                                               *s.Date
	CompanyName, CompanyDescription, CompanyLogoURL, CompanyURL, JobTitle string
	Achievements                                                          []string
	DisplayOrder                                                          int
}
type Education struct {
	ID                                         s.ID
	StartDate                                  s.Date
	EndDate                                    *s.Date
	InstitutionName, FieldOfStudy, DegreeLevel string
	DisplayOrder                               int
}
type Course struct {
	ID                                                                                 s.ID
	Title, ProviderName                                                                string
	DurationHours                                                                      *int
	IssuedOn                                                                           *s.Date
	Topics, CredentialKind, CertificateImageURL, CertificateDocumentURL, CredentialURL string
	DisplayOrder                                                                       int
}
type Link struct {
	ID                           s.ID
	Title, URL, LogoURL, IconKey string
	DisplayOrder                 int
}
type Language struct {
	ID                s.ID
	Name, Proficiency string
	DisplayOrder      int
}
type SkillGroup struct {
	ID           s.ID
	Name         string
	DisplayOrder int
	SkillIDs     []s.ID
}
type Resume struct {
	s.Root
	Summary                     []string
	Experiences                 []Experience
	Education                   []Education
	ProjectIDs                  []s.ID
	SkillGroups                 []SkillGroup
	Courses                     []Course
	Links                       []Link
	Languages                   []Language
	CVDocumentURL, CVPreviewURL string
}

func (r Resume) SkillIDs() []s.ID {
	ids := []s.ID{}
	seen := map[s.ID]bool{}
	for _, g := range r.SkillGroups {
		for _, id := range g.SkillIDs {
			if !seen[id] {
				ids = append(ids, id)
				seen[id] = true
			}
		}
	}
	return ids
}
func (r Resume) Validate() error {
	if e := r.Root.Validate(); e != nil {
		return e
	}
	if len(r.Summary) == 0 || !s.UniqueIDs(r.ProjectIDs) || !s.URL(r.CVDocumentURL, true, true) || !s.URL(r.CVPreviewURL, true, true) {
		return s.Invalid("invalid resume")
	}
	for _, p := range r.Summary {
		if !s.Required(p, 20000) {
			return s.Invalid("invalid summary")
		}
	}
	seen := map[s.ID]bool{}
	child := func(id s.ID, order int) bool {
		if !id.Valid() || order < 0 || seen[id] {
			return false
		}
		seen[id] = true
		return true
	}
	for _, x := range r.Experiences {
		if !child(x.ID, x.DisplayOrder) || !s.Dates(x.StartDate, x.EndDate) || !s.Required(x.CompanyName, 300) || !s.Required(x.JobTitle, 300) || !s.URL(x.CompanyLogoURL, true, true) || !s.URL(x.CompanyURL, true, false) {
			return s.Invalid("invalid experience")
		}
	}
	for _, x := range r.Education {
		if !child(x.ID, x.DisplayOrder) || !s.Dates(x.StartDate, x.EndDate) || !s.Required(x.InstitutionName, 300) || !s.Required(x.FieldOfStudy, 300) {
			return s.Invalid("invalid education")
		}
		switch x.DegreeLevel {
		case "Bachelor", "Master", "Doctorate", "Other":
		default:
			return s.Invalid("invalid degree")
		}
	}
	for _, x := range r.Courses {
		if !child(x.ID, x.DisplayOrder) || !s.Required(x.Title, 300) || !s.Required(x.ProviderName, 300) || x.DurationHours != nil && *x.DurationHours <= 0 || x.IssuedOn != nil && !x.IssuedOn.Valid() || !s.URL(x.CertificateImageURL, true, true) || !s.URL(x.CertificateDocumentURL, true, true) || !s.URL(x.CredentialURL, true, false) {
			return s.Invalid("invalid course")
		}
		switch x.CredentialKind {
		case "", "Training", "Certification", "Attendance":
		default:
			return s.Invalid("invalid credential kind")
		}
	}
	for _, x := range r.Links {
		if !child(x.ID, x.DisplayOrder) || !s.Required(x.Title, 160) || !s.URL(x.URL, false, false) || !s.URL(x.LogoURL, true, true) {
			return s.Invalid("invalid link")
		}
	}
	for _, x := range r.Languages {
		if !child(x.ID, x.DisplayOrder) || !s.Required(x.Name, 160) || !s.Required(x.Proficiency, 160) {
			return s.Invalid("invalid language")
		}
	}
	for _, x := range r.SkillGroups {
		if !child(x.ID, x.DisplayOrder) || !s.Required(x.Name, 160) || !s.UniqueIDs(x.SkillIDs) {
			return s.Invalid("invalid skill group")
		}
	}
	return nil
}
func (r *Resume) ChangeSummary(summary []string) error {
	q := *r
	q.Summary = append([]string{}, summary...)
	if e := q.Validate(); e != nil {
		return e
	}
	*r = q
	return nil
}
func (r *Resume) SetProjects(ids []s.ID) error {
	if !s.UniqueIDs(ids) {
		return s.Invalid("invalid projects")
	}
	r.ProjectIDs = append([]s.ID{}, ids...)
	return nil
}
func (r *Resume) SetSkillGroups(groups []SkillGroup) error {
	q := *r
	q.SkillGroups = groups
	if e := q.Validate(); e != nil {
		return e
	}
	*r = q
	return nil
}

type Repository interface {
	GetByID(context.Context, s.ID) (*Resume, error)
	Add(context.Context, *Resume) error
	Save(context.Context, *Resume, int64) error
	Delete(context.Context, s.ID, int64) error
}

// Child operations apply on a copy, then validate the entire owning aggregate.
func addChild[T any](items []T, id s.ID, value T, key func(T) s.ID) ([]T, error) {
	out := append([]T{}, items...)
	for _, v := range out {
		if key(v) == id {
			return nil, s.ErrConflict
		}
	}
	return append(out, value), nil
}
func updateChild[T any](items []T, id s.ID, value T, key func(T) s.ID) ([]T, error) {
	out := append([]T{}, items...)
	for i, v := range out {
		if key(v) == id {
			out[i] = value
			return out, nil
		}
	}
	return nil, s.ErrNotFound
}
func removeChild[T any](items []T, id s.ID, key func(T) s.ID) ([]T, error) {
	out := append([]T{}, items...)
	for i, v := range out {
		if key(v) == id {
			return append(out[:i], out[i+1:]...), nil
		}
	}
	return nil, s.ErrNotFound
}
func (r *Resume) apply(q Resume) error {
	if e := q.Validate(); e != nil {
		return e
	}
	*r = q
	return nil
}

func (r *Resume) AddExperience(x Experience) error {
	q := *r
	var e error
	q.Experiences, e = addChild(r.Experiences, x.ID, x, func(x Experience) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) UpdateExperience(x Experience) error {
	q := *r
	var e error
	q.Experiences, e = updateChild(r.Experiences, x.ID, x, func(x Experience) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) RemoveExperience(id s.ID) error {
	q := *r
	var e error
	q.Experiences, e = removeChild(r.Experiences, id, func(x Experience) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) AddEducation(x Education) error {
	q := *r
	var e error
	q.Education, e = addChild(r.Education, x.ID, x, func(x Education) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) UpdateEducation(x Education) error {
	q := *r
	var e error
	q.Education, e = updateChild(r.Education, x.ID, x, func(x Education) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) RemoveEducation(id s.ID) error {
	q := *r
	var e error
	q.Education, e = removeChild(r.Education, id, func(x Education) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) AddCourse(x Course) error {
	q := *r
	var e error
	q.Courses, e = addChild(r.Courses, x.ID, x, func(x Course) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) UpdateCourse(x Course) error {
	q := *r
	var e error
	q.Courses, e = updateChild(r.Courses, x.ID, x, func(x Course) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) RemoveCourse(id s.ID) error {
	q := *r
	var e error
	q.Courses, e = removeChild(r.Courses, id, func(x Course) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) AddLink(x Link) error {
	q := *r
	var e error
	q.Links, e = addChild(r.Links, x.ID, x, func(x Link) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) UpdateLink(x Link) error {
	q := *r
	var e error
	q.Links, e = updateChild(r.Links, x.ID, x, func(x Link) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) RemoveLink(id s.ID) error {
	q := *r
	var e error
	q.Links, e = removeChild(r.Links, id, func(x Link) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) AddLanguage(x Language) error {
	q := *r
	var e error
	q.Languages, e = addChild(r.Languages, x.ID, x, func(x Language) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) UpdateLanguage(x Language) error {
	q := *r
	var e error
	q.Languages, e = updateChild(r.Languages, x.ID, x, func(x Language) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) RemoveLanguage(id s.ID) error {
	q := *r
	var e error
	q.Languages, e = removeChild(r.Languages, id, func(x Language) s.ID { return x.ID })
	if e != nil {
		return e
	}
	return r.apply(q)
}

func (r *Resume) SetCVAssets(document, preview string) error {
	q := *r
	q.CVDocumentURL = document
	q.CVPreviewURL = preview
	return r.apply(q)
}
