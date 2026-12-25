package article

import (
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"testing"
)

func TestPublishRequiresBodyOrURL(t *testing.T) {
	a := Article{Root: s.NewRoot(testutil.NewID()), Slug: "sample", Title: "Sample", Description: "Description", Type: s.Normal, Status: s.Draft, PublishedOn: "2025-01-02"}
	if e := a.Publish(); e == nil || a.Status != s.Draft {
		t.Fatal("invalid publication")
	}
	a.MediumURL = "https://medium.com/sample"
	if e := a.Publish(); e != nil || a.Status != s.Published {
		t.Fatal(e)
	}
}
