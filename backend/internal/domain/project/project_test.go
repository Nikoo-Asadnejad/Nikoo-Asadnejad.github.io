package project

import (
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"testing"
)

func TestOrderingAndSkills(t *testing.T) {
	a, b := testutil.NewID(), testutil.NewID()
	p := Project{Root: s.NewRoot(testutil.NewID()), Slug: "sample", Title: "Sample", Description: "Description", RepositoryURL: "https://example.com", Type: s.Normal, Status: s.Draft}
	if e := p.SetSkills([]s.ID{a}, []s.ID{b}); e == nil {
		t.Fatal("accepted foreign featured skill")
	}
	if e := p.SetSkills([]s.ID{a}, []s.ID{a}); e != nil {
		t.Fatal(e)
	}
	if e := p.SetDisplayOrder(-1); e == nil {
		t.Fatal("accepted negative order")
	}
	if e := p.Publish(); e != nil {
		t.Fatal(e)
	}
	p.Feature(true)
	if p.Status != s.Published || p.Type != s.Featured {
		t.Fatal("featured changed visibility")
	}
}
