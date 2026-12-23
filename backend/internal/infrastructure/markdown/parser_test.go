package markdown

import (
	"encoding/json"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/seed"
	"os"
	"testing"
)

func TestSectionAnchorsAndTables(t *testing.T) {
	v, n := (Parser{}).Parse("# Title\n## Table of contents\n- ignore\n## Commands\n| Command | Detail |\n| --- | --- |\n| `a|b` | text |\n```sh\n  abc\n```\n## Commands\n- item\n")
	if n != 1 || len(v) != 2 || v[0].ID != "commands" || v[1].ID != "commands-2" || v[0].Blocks[0].Rows[0][0] != "`a|b`" || v[0].Blocks[1].Code != "  abc" {
		t.Fatalf("unexpected result: %#v %d", v, n)
	}
}
func TestAllSeedSheets(t *testing.T) {
	b, e := os.ReadFile("../../../seed/content.json")
	if e != nil {
		t.Fatal(e)
	}
	var c seed.Content
	if e = json.Unmarshal(b, &c); e != nil {
		t.Fatal(e)
	}
	expected := map[string][2]int{"linux": {17, 505}, "git": {13, 121}, "kubernetes": {12, 45}, "docker": {13, 118}}
	for _, x := range c.CheatSheets {
		v, n := (Parser{}).Parse(x.BodyMarkdown)
		if want := expected[x.Slug]; len(v) != want[0] || n != want[1] {
			t.Errorf("%s: %d sections, %d commands", x.Slug, len(v), n)
		}
	}
}
