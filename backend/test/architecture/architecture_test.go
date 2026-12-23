package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestDependencyDirection(t *testing.T) {
	for _, dir := range []string{"domain", "application"} {
		root := filepath.Join("..", "..", "internal", dir)
		e := filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			f, e := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if e != nil {
				return e
			}
			for _, i := range f.Imports {
				p := i.Path.Value
				if strings.Contains(p, "/internal/infrastructure/") || strings.Contains(p, "/internal/transport/") || strings.Contains(p, "gorm.io") || strings.Contains(p, "go-redis") || dir == "domain" && strings.Contains(p, "/internal/application/") {
					t.Errorf("%s imports forbidden layer %s", path, p)
				}
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
	}
}

func TestTransportDoesNotOwnDataCaching(t *testing.T) {
	root := filepath.Join("..", "..", "internal", "transport")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, e := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if e != nil {
			return e
		}
		for _, i := range f.Imports {
			p := i.Path.Value
			if strings.Contains(p, "/internal/infrastructure/") || strings.Contains(p, "/internal/application/caching") || strings.Contains(p, "/internal/application/ports") || strings.Contains(p, "go-redis") || strings.Contains(p, "gorm.io") {
				t.Errorf("transport %s imports %s instead of invoking a use case", path, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
