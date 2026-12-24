package seed

import (
	"encoding/json"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"os"
	"testing"
)

func TestSeedContentValid(t *testing.T) {
	b, e := os.ReadFile("../../../../seed/content.json")
	if e != nil {
		t.Fatal(e)
	}
	var c Content
	if e = json.Unmarshal(b, &c); e != nil {
		t.Fatal(e)
	}
	if e = c.Profile.Validate(); e != nil {
		t.Fatal(e)
	}
	if e = c.Resume.Validate(); e != nil {
		t.Fatal(e)
	}
	links := map[s.ID]bool{}
	for _, x := range c.Links {
		if e = x.Validate(); e != nil {
			t.Fatal(e)
		}
		links[x.ID] = true
	}
	contacts := map[s.ID]bool{}
	for _, x := range c.Contacts {
		if e = x.Validate(); e != nil {
			t.Fatal(e)
		}
		contacts[x.ID] = true
		for _, id := range x.LinkIDs {
			if !links[id] {
				t.Fatal("missing contact link")
			}
		}
	}
	for _, id := range append(c.Profile.LinkIDs, c.Resume.LinkIDs...) {
		if !links[id] {
			t.Fatal("missing selected link")
		}
	}
	for _, id := range c.Resume.ContactIDs {
		if !contacts[id] {
			t.Fatal("missing selected contact")
		}
	}
	skills := map[s.ID]bool{}
	projects := map[s.ID]bool{}
	for _, x := range c.Skills {
		if e = x.Validate(); e != nil {
			t.Fatalf("skill %s: %v", x.Name, e)
		}
		if skills[x.ID] {
			t.Fatal("duplicate skill")
		}
		skills[x.ID] = true
	}
	check := func(ids []s.ID) {
		for _, id := range ids {
			if !skills[id] {
				t.Fatalf("missing skill %s", id)
			}
		}
	}
	check(c.Profile.HighlightSkillIDs)
	check(c.Resume.SkillIDs())
	for _, x := range c.Projects {
		if e = x.Validate(); e != nil {
			t.Fatalf("project %s: %v", x.Slug, e)
		}
		projects[x.ID] = true
		check(x.SkillIDs)
	}
	for _, id := range c.Resume.ProjectIDs {
		if !projects[id] {
			t.Fatal("missing project")
		}
	}
	slugs := map[string]bool{}
	for _, x := range c.Articles {
		if e = x.Validate(); e != nil {
			t.Fatalf("article %s: %v", x.Slug, e)
		}
		if slugs[x.Slug] {
			t.Fatal("duplicate article slug")
		}
		slugs[x.Slug] = true
	}
	if len(c.CheatSheets) != 4 {
		t.Fatal("missing cheat sheets")
	}
	for _, x := range c.CheatSheets {
		if e = x.Validate(); e != nil {
			t.Fatalf("cheat sheet %s: %v", x.Slug, e)
		}
		check(x.SkillIDs)
	}
}
