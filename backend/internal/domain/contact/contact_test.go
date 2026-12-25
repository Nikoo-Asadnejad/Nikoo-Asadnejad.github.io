package contact

import (
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/testutil"
	"testing"
)

func TestContactValidation(t *testing.T) {
	x := Contact{Root: s.NewRoot(testutil.NewID()), Email: "nikoo@example.com", Phone: "+49123456789", LinkIDs: []s.ID{testutil.NewID()}}
	if e := x.Validate(); e != nil {
		t.Fatal(e)
	}
	x.Email = "not-email"
	if e := x.Validate(); e == nil {
		t.Fatal("invalid email accepted")
	}
	x.Email = ""
	x.Phone = ""
	if e := x.Validate(); e == nil {
		t.Fatal("empty contact accepted")
	}
	x.Phone = "+49123456789"
	x.LinkIDs = append(x.LinkIDs, x.LinkIDs[0])
	if e := x.Validate(); e == nil {
		t.Fatal("duplicate link IDs accepted")
	}
}
