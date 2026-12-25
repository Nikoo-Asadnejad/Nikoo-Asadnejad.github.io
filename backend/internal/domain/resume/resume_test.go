package resume

import (
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"testing"
)

func TestInvalidChildIsNotApplied(t *testing.T) {
	r := Resume{Root: s.NewRoot(testutil.NewID()), Summary: []string{"Summary"}}
	end := s.Date("2020-01")
	x := Experience{ID: testutil.NewID(), StartDate: "2022-01", EndDate: &end, CompanyName: "Company", JobTitle: "Engineer"}
	if e := r.AddExperience(x); e == nil {
		t.Fatal("accepted invalid date")
	}
	if len(r.Experiences) != 0 {
		t.Fatal("invalid child was applied")
	}
	x.EndDate = nil
	if e := r.AddExperience(x); e != nil {
		t.Fatal(e)
	}
	x.JobTitle = ""
	if e := r.UpdateExperience(x); e == nil {
		t.Fatal("accepted empty role")
	}
	if r.Experiences[0].JobTitle != "Engineer" {
		t.Fatal("invalid update applied")
	}
	if e := r.RemoveExperience(x.ID); e != nil || len(r.Experiences) != 0 {
		t.Fatal(e)
	}
}
