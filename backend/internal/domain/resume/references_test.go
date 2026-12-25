package resume

import (
	"errors"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"testing"
)

func TestReferencesDoNotOwnRoots(t *testing.T) {
	a, b, c := testutil.NewID(), testutil.NewID(), testutil.NewID()
	g := testutil.NewID()
	r := Resume{Root: s.NewRoot(testutil.NewID()), Summary: []string{"Summary"}, ContactIDs: []s.ID{a}, SkillGroups: []SkillGroup{{ID: g, Name: "Backend", SkillIDs: []s.ID{a}}}}
	if e := r.PatchContacts([]s.ID{b}, []s.ID{a}); e != nil {
		t.Fatal(e)
	}
	if len(r.ContactIDs) != 1 || r.ContactIDs[0] != b {
		t.Fatal("wrong selection")
	}
	if e := r.PatchSkills(g, []s.ID{b}, []s.ID{a}); e != nil {
		t.Fatal(e)
	}
	if r.SkillIDs()[0] != b {
		t.Fatal("wrong group selection")
	}
	if e := r.PatchSkills(c, []s.ID{a}, nil); !errors.Is(e, s.ErrNotFound) {
		t.Fatal(e)
	}
	if e := r.PatchContacts([]s.ID{c}, []s.ID{c}); e == nil {
		t.Fatal("overlapping patch accepted")
	}
	if r.ContactIDs[0] != b {
		t.Fatal("failed patch mutated references")
	}
}
func TestReferencePatchPreservesOrderAndRejectsDuplicateInput(t *testing.T) {
	a, b, c := testutil.NewID(), testutil.NewID(), testutil.NewID()
	got, e := s.PatchReferences([]s.ID{a, b}, []s.ID{b, c}, []s.ID{a})
	if e != nil || len(got) != 2 || got[0] != b || got[1] != c {
		t.Fatalf("%v %v", got, e)
	}
	if _, e = s.PatchReferences(nil, []s.ID{a, a}, nil); e == nil {
		t.Fatal("duplicate accepted")
	}
}
