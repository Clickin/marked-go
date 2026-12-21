package marked

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMapping(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	declared := make(map[string]bool)
	missing := make(map[string]bool)
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := goparser.ParseFile(token.NewFileSet(), file, nil, goparser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				key := file + ":" + d.Name.Name
				declared[key], missing[key] = true, true
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						declared[file+":"+s.Name.Name] = true
					case *ast.ValueSpec:
						for _, name := range s.Names {
							declared[file+":"+name.Name] = true
						}
					}
				}
			}
		}
	}

	data, err := os.ReadFile("MAPPING.md")
	if err != nil {
		t.Fatal(err)
	}
	items := make(map[string]bool)
	counts := map[string]int{"regex": 0, "regex-adapted": 0, "scanner": 0, "not-ported": 0}
	for i, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "|") || strings.HasPrefix(line, "| Marked item |") || strings.HasPrefix(line, "|---") {
			continue
		}
		cols := strings.Split(line, "|")
		if len(cols) != 6 {
			t.Fatalf("MAPPING.md:%d: expected four columns", i+1)
		}
		item, locations, kind := strings.TrimSpace(cols[1]), strings.TrimSpace(cols[2]), strings.TrimSpace(cols[3])
		if items[item] {
			t.Errorf("MAPPING.md:%d: duplicate %s", i+1, item)
		}
		items[item] = true
		if _, ok := counts[kind]; !ok {
			t.Errorf("MAPPING.md:%d: unknown kind %q", i+1, kind)
		}
		counts[kind]++
		if kind == "not-ported" && locations == "—" {
			continue
		}
		for location := range strings.SplitSeq(locations, ",") {
			key := strings.Trim(strings.TrimSpace(location), "`")
			if !declared[key] {
				t.Errorf("MAPPING.md:%d: unknown declaration %q", i+1, key)
			}
			delete(missing, key)
		}
	}
	for key := range missing {
		t.Errorf("MAPPING.md: missing function %s", key)
	}
	t.Logf("%d rows: %v", len(items), counts)
}
