package resume_test

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	usecase "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/course"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/education"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/experience"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/resume/language"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/contact"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/skill"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"testing"
)

type memory struct {
	ports.Work
	root          *resume.Resume
	invalidations int
	failOutbox    bool
	known         map[s.ID]bool
}
type resumeRepo struct {
	resume.Repository
	m *memory
}

func (r resumeRepo) Get(context.Context) (*resume.Resume, error) { return r.m.root, nil }
func (r resumeRepo) Save(_ context.Context, x *resume.Resume, v int64) error {
	if r.m.root.Version != v {
		return s.ErrConflict
	}
	if e := x.Validate(); e != nil {
		return e
	}
	x.Version = v + 1
	r.m.root = x
	return nil
}
func (m *memory) Resumes() resume.Repository { return resumeRepo{m: m} }

type contacts struct {
	contact.Repository
	known map[s.ID]bool
}

func (c contacts) GetByID(_ context.Context, id s.ID) (*contact.Contact, error) {
	if !c.known[id] {
		return nil, s.ErrNotFound
	}
	return &contact.Contact{Root: s.NewRoot(id), Email: "x@example.com"}, nil
}
func (m *memory) Contacts() contact.Repository { return contacts{known: m.known} }

type skills struct {
	skill.Repository
	known map[s.ID]bool
}

func (c skills) GetByID(_ context.Context, id s.ID) (*skill.Skill, error) {
	if !c.known[id] {
		return nil, s.ErrNotFound
	}
	return &skill.Skill{Root: s.NewRoot(id), Name: "Go"}, nil
}
func (m *memory) Skills() skill.Repository { return skills{known: m.known} }
func (m *memory) EnqueueInvalidation(context.Context) error {
	if m.failOutbox {
		return s.ErrUnavailable
	}
	m.invalidations++
	return nil
}
func (m *memory) Within(ctx context.Context, fn func(ports.Work) error) error {
	b, _ := json.Marshal(m.root)
	snapshot := new(resume.Resume)
	_ = json.Unmarshal(b, snapshot)
	count := m.invalidations
	if e := fn(m); e != nil {
		m.root = snapshot
		m.invalidations = count
		return e
	}
	return nil
}
func setup() (*memory, context.Context, command.Transaction) {
	m := &memory{root: &resume.Resume{Root: s.NewRoot(testutil.NewID()), Summary: []string{"Summary"}}, known: map[s.ID]bool{}}
	ctx := security.WithActor(context.Background(), security.Actor{ID: testutil.NewID(), Permissions: []string{"resume.read", "resume.update"}})
	return m, ctx, command.Transaction{UOW: m}
}

func TestContactAndSkillReferenceMutationIsAtomic(t *testing.T) {
	m, ctx, tx := setup()
	id := testutil.NewID()
	m.known[id] = true
	h := usecase.PatchContactsHandler{Transaction: tx}
	v, e := h.Handle(ctx, usecase.PatchContactsCommand{Add: []s.ID{id}}, 1)
	if e != nil || v != 2 || m.root.ContactIDs[0] != id || m.invalidations != 1 {
		t.Fatalf("%d %v", v, e)
	}
	if _, e = h.Handle(ctx, usecase.PatchContactsCommand{Remove: []s.ID{id}}, 1); !errors.Is(e, s.ErrConflict) {
		t.Fatal("stale selection applied", e)
	}
	missing := testutil.NewID()
	if _, e = h.Handle(ctx, usecase.PatchContactsCommand{Add: []s.ID{missing}}, 2); !errors.Is(e, s.ErrNotFound) {
		t.Fatal("missing contact accepted", e)
	}
	m.failOutbox = true
	if _, e = h.Handle(ctx, usecase.PatchContactsCommand{Remove: []s.ID{id}}, 2); !errors.Is(e, s.ErrUnavailable) {
		t.Fatal(e)
	}
	if m.root.Version != 2 || len(m.root.ContactIDs) != 1 {
		t.Fatal("rollback lost contact")
	}
	m.failOutbox = false
	group := testutil.NewID()
	m.root.SkillGroups = []resume.SkillGroup{{ID: group, Name: "Backend"}}
	if _, e = (usecase.PatchSkillsHandler{Transaction: tx}).Handle(ctx, usecase.PatchSkillsCommand{GroupID: group, Add: []s.ID{id}}, 2); e != nil {
		t.Fatal(e)
	}
	if m.root.SkillIDs()[0] != id {
		t.Fatal("skill selection missing")
	}
}
func TestAuthorizationPrecedesResumeRead(t *testing.T) {
	_, _, tx := setup()
	_, e := (usecase.PatchContactsHandler{Transaction: tx}).Handle(context.Background(), usecase.PatchContactsCommand{}, 1)
	if !errors.Is(e, s.ErrUnauthorized) {
		t.Fatal(e)
	}
	ctx := security.WithActor(context.Background(), security.Actor{ID: testutil.NewID(), Permissions: []string{"resume.read"}})
	_, e = (usecase.PatchContactsHandler{Transaction: tx}).Handle(ctx, usecase.PatchContactsCommand{}, 1)
	if !errors.Is(e, s.ErrForbidden) {
		t.Fatal(e)
	}
}
func TestExperienceCRUD(t *testing.T) {
	m, ctx, tx := setup()
	created, e := (experience.CreateHandler{Transaction: tx}).Handle(ctx, experience.Fields{StartDate: "2020", CompanyName: "Company", JobTitle: "Engineer"}, 1)
	if e != nil || created.ResumeVersion != 2 {
		t.Fatalf("create: %+v %v", created, e)
	}
	id := created.Item.ID
	got, e := (experience.GetHandler{Reader: m}).Handle(ctx, id)
	if e != nil || got.Item.ID != id {
		t.Fatal("get", e)
	}
	list, e := (experience.ListHandler{Reader: m}).Handle(ctx)
	if e != nil || len(list.Items) != 1 {
		t.Fatal("list", e)
	}
	updated, e := (experience.PatchHandler{Transaction: tx}).Handle(ctx, id, map[string]json.RawMessage{"jobTitle": json.RawMessage(`"Updated"`)}, 2)
	if e != nil || updated.Item.JobTitle != "Updated" {
		t.Fatal("patch", e)
	}
	if _, e = (experience.PatchHandler{Transaction: tx}).Handle(ctx, id, map[string]json.RawMessage{"id": json.RawMessage(`"bad"`)}, 3); !errors.Is(e, s.ErrInvalid) {
		t.Fatal("mass assignment accepted", e)
	}
	if m.root.Version != 3 {
		t.Fatal("invalid patch changed root version")
	}
	if _, e = (experience.UpdateHandler{Transaction: tx}).Handle(ctx, id, experience.Fields{StartDate: "2020", CompanyName: "Company", JobTitle: "Engineer"}, 2); !errors.Is(e, s.ErrConflict) {
		t.Fatal("stale write accepted", e)
	}
	v, e := (experience.DeleteHandler{Transaction: tx}).Handle(ctx, id, 3)
	if e != nil || v != 4 {
		t.Fatal("delete", e)
	}
	if _, e = (experience.GetHandler{Reader: m}).Handle(ctx, id); !errors.Is(e, s.ErrNotFound) {
		t.Fatal("deleted child exists", e)
	}
}
func TestEducationCRUD(t *testing.T) {
	m, ctx, tx := setup()
	created, e := (education.CreateHandler{Transaction: tx}).Handle(ctx, education.Fields{StartDate: "2020", InstitutionName: "University", FieldOfStudy: "Software", DegreeLevel: "Master"}, 1)
	if e != nil || created.ResumeVersion != 2 {
		t.Fatalf("create: %+v %v", created, e)
	}
	id := created.Item.ID
	got, e := (education.GetHandler{Reader: m}).Handle(ctx, id)
	if e != nil || got.Item.ID != id {
		t.Fatal("get", e)
	}
	list, e := (education.ListHandler{Reader: m}).Handle(ctx)
	if e != nil || len(list.Items) != 1 {
		t.Fatal("list", e)
	}
	updated, e := (education.PatchHandler{Transaction: tx}).Handle(ctx, id, map[string]json.RawMessage{"fieldOfStudy": json.RawMessage(`"Updated"`)}, 2)
	if e != nil || updated.Item.FieldOfStudy != "Updated" {
		t.Fatal("patch", e)
	}
	if _, e = (education.PatchHandler{Transaction: tx}).Handle(ctx, id, map[string]json.RawMessage{"id": json.RawMessage(`"bad"`)}, 3); !errors.Is(e, s.ErrInvalid) {
		t.Fatal("mass assignment accepted", e)
	}
	if m.root.Version != 3 {
		t.Fatal("invalid patch changed root version")
	}
	if _, e = (education.UpdateHandler{Transaction: tx}).Handle(ctx, id, education.Fields{StartDate: "2020", InstitutionName: "University", FieldOfStudy: "Software", DegreeLevel: "Master"}, 2); !errors.Is(e, s.ErrConflict) {
		t.Fatal("stale write accepted", e)
	}
	v, e := (education.DeleteHandler{Transaction: tx}).Handle(ctx, id, 3)
	if e != nil || v != 4 {
		t.Fatal("delete", e)
	}
	if _, e = (education.GetHandler{Reader: m}).Handle(ctx, id); !errors.Is(e, s.ErrNotFound) {
		t.Fatal("deleted child exists", e)
	}
}
func TestLanguageCRUD(t *testing.T) {
	m, ctx, tx := setup()
	created, e := (language.CreateHandler{Transaction: tx}).Handle(ctx, language.Fields{Name: "French", Proficiency: "Basic"}, 1)
	if e != nil || created.ResumeVersion != 2 {
		t.Fatalf("create: %+v %v", created, e)
	}
	id := created.Item.ID
	got, e := (language.GetHandler{Reader: m}).Handle(ctx, id)
	if e != nil || got.Item.ID != id {
		t.Fatal("get", e)
	}
	list, e := (language.ListHandler{Reader: m}).Handle(ctx)
	if e != nil || len(list.Items) != 1 {
		t.Fatal("list", e)
	}
	updated, e := (language.PatchHandler{Transaction: tx}).Handle(ctx, id, map[string]json.RawMessage{"proficiency": json.RawMessage(`"Updated"`)}, 2)
	if e != nil || updated.Item.Proficiency != "Updated" {
		t.Fatal("patch", e)
	}
	if _, e = (language.PatchHandler{Transaction: tx}).Handle(ctx, id, map[string]json.RawMessage{"id": json.RawMessage(`"bad"`)}, 3); !errors.Is(e, s.ErrInvalid) {
		t.Fatal("mass assignment accepted", e)
	}
	if m.root.Version != 3 {
		t.Fatal("invalid patch changed root version")
	}
	if _, e = (language.UpdateHandler{Transaction: tx}).Handle(ctx, id, language.Fields{Name: "French", Proficiency: "Basic"}, 2); !errors.Is(e, s.ErrConflict) {
		t.Fatal("stale write accepted", e)
	}
	v, e := (language.DeleteHandler{Transaction: tx}).Handle(ctx, id, 3)
	if e != nil || v != 4 {
		t.Fatal("delete", e)
	}
	if _, e = (language.GetHandler{Reader: m}).Handle(ctx, id); !errors.Is(e, s.ErrNotFound) {
		t.Fatal("deleted child exists", e)
	}
}
func TestCourseCRUD(t *testing.T) {
	m, ctx, tx := setup()
	created, e := (course.CreateHandler{Transaction: tx}).Handle(ctx, course.Fields{Title: "Course", ProviderName: "Institute"}, 1)
	if e != nil || created.ResumeVersion != 2 {
		t.Fatalf("create: %+v %v", created, e)
	}
	id := created.Item.ID
	got, e := (course.GetHandler{Reader: m}).Handle(ctx, id)
	if e != nil || got.Item.ID != id {
		t.Fatal("get", e)
	}
	list, e := (course.ListHandler{Reader: m}).Handle(ctx)
	if e != nil || len(list.Items) != 1 {
		t.Fatal("list", e)
	}
	updated, e := (course.PatchHandler{Transaction: tx}).Handle(ctx, id, map[string]json.RawMessage{"title": json.RawMessage(`"Updated"`)}, 2)
	if e != nil || updated.Item.Title != "Updated" {
		t.Fatal("patch", e)
	}
	if _, e = (course.PatchHandler{Transaction: tx}).Handle(ctx, id, map[string]json.RawMessage{"id": json.RawMessage(`"bad"`)}, 3); !errors.Is(e, s.ErrInvalid) {
		t.Fatal("mass assignment accepted", e)
	}
	if m.root.Version != 3 {
		t.Fatal("invalid patch changed root version")
	}
	if _, e = (course.UpdateHandler{Transaction: tx}).Handle(ctx, id, course.Fields{Title: "Course", ProviderName: "Institute"}, 2); !errors.Is(e, s.ErrConflict) {
		t.Fatal("stale write accepted", e)
	}
	v, e := (course.DeleteHandler{Transaction: tx}).Handle(ctx, id, 3)
	if e != nil || v != 4 {
		t.Fatal("delete", e)
	}
	if _, e = (course.GetHandler{Reader: m}).Handle(ctx, id); !errors.Is(e, s.ErrNotFound) {
		t.Fatal("deleted child exists", e)
	}
}

func (m *memory) ListExperiencesAdmin(context.Context) (experience.ListResult, error) {
	out := experience.ListResult{ResumeVersion: m.root.Version, Items: []experience.Item{}}
	for _, x := range m.root.Experiences {
		out.Items = append(out.Items, experience.FromEntity(x))
	}
	return out, nil
}
func (m *memory) GetExperienceAdmin(ctx context.Context, id s.ID) (experience.Result, error) {
	list, _ := m.ListExperiencesAdmin(ctx)
	for _, x := range list.Items {
		if x.ID == id {
			return experience.Result{ResumeVersion: list.ResumeVersion, Item: x}, nil
		}
	}
	return experience.Result{}, s.ErrNotFound
}

func (m *memory) ListEducationAdmin(context.Context) (education.ListResult, error) {
	out := education.ListResult{ResumeVersion: m.root.Version, Items: []education.Item{}}
	for _, x := range m.root.Education {
		out.Items = append(out.Items, education.FromEntity(x))
	}
	return out, nil
}
func (m *memory) GetEducationAdmin(ctx context.Context, id s.ID) (education.Result, error) {
	list, _ := m.ListEducationAdmin(ctx)
	for _, x := range list.Items {
		if x.ID == id {
			return education.Result{ResumeVersion: list.ResumeVersion, Item: x}, nil
		}
	}
	return education.Result{}, s.ErrNotFound
}

func (m *memory) ListLanguagesAdmin(context.Context) (language.ListResult, error) {
	out := language.ListResult{ResumeVersion: m.root.Version, Items: []language.Item{}}
	for _, x := range m.root.Languages {
		out.Items = append(out.Items, language.FromEntity(x))
	}
	return out, nil
}
func (m *memory) GetLanguageAdmin(ctx context.Context, id s.ID) (language.Result, error) {
	list, _ := m.ListLanguagesAdmin(ctx)
	for _, x := range list.Items {
		if x.ID == id {
			return language.Result{ResumeVersion: list.ResumeVersion, Item: x}, nil
		}
	}
	return language.Result{}, s.ErrNotFound
}

func (m *memory) ListCoursesAdmin(context.Context) (course.ListResult, error) {
	out := course.ListResult{ResumeVersion: m.root.Version, Items: []course.Item{}}
	for _, x := range m.root.Courses {
		out.Items = append(out.Items, course.FromEntity(x))
	}
	return out, nil
}
func (m *memory) GetCourseAdmin(ctx context.Context, id s.ID) (course.Result, error) {
	list, _ := m.ListCoursesAdmin(ctx)
	for _, x := range list.Items {
		if x.ID == id {
			return course.Result{ResumeVersion: list.ResumeVersion, Item: x}, nil
		}
	}
	return course.Result{}, s.ErrNotFound
}

func (m *memory) RecordAudit(context.Context) error    { return nil }
func (m *memory) EnqueueRebuild(context.Context) error { return nil }

func (m *memory) NextID(context.Context) (s.ID, error) { return testutil.NewID(), nil }
