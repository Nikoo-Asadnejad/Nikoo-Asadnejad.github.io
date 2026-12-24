package main

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
)

func main() {
	out := map[string]any{}
	root := "internal"
	filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, e := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if e != nil {
			panic(e)
		}
		imports := map[string]string{}
		for _, i := range f.Imports {
			p, _ := strconv.Unquote(i.Path.Value)
			alias := filepath.Base(p)
			if i.Name != nil {
				alias = i.Name.Name
			}
			imports[alias] = p
		}
		pkg := filepath.ToSlash(filepath.Dir(path))
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				fields := []any{}
				for _, field := range st.Fields.List {
					var b bytes.Buffer
					_ = printer.Fprint(&b, token.NewFileSet(), field.Type)
					tag := ""
					if field.Tag != nil {
						t, _ := strconv.Unquote(field.Tag.Value)
						tag = reflect.StructTag(t).Get("json")
					}
					names := []string{}
					for _, n := range field.Names {
						names = append(names, n.Name)
					}
					fields = append(fields, map[string]any{"names": names, "type": b.String(), "tag": tag})
				}
				out[pkg+"."+ts.Name.Name] = map[string]any{"imports": imports, "fields": fields, "package": pkg}
			}
		}
		return nil
	})
	_ = json.NewEncoder(os.Stdout).Encode(out)
}
