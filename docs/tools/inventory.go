//go:build ignore

// Source-only public surface inventory. Run: go run docs/tools/inventory.go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type Row struct {
	ID            string         `json:"id"`
	Identifier    string         `json:"identifier"`
	Package       string         `json:"package"`
	Symbol        string         `json:"symbol"`
	Source        map[string]any `json:"source"`
	Signature     string         `json:"signature"`
	Allowed       []string       `json:"allowedValues"`
	Default       string         `json:"default"`
	Required      string         `json:"required"`
	Runtime       string         `json:"runtime"`
	Documentation string         `json:"documentation"`
	Description   string         `json:"description"`
	Example       string         `json:"exampleTestReference"`
	Coverage      string         `json:"coverage"`
	JSONTag       string         `json:"jsonTag,omitempty"`
}

func main() {
	root, _ := os.Getwd()
	if result, err := exec.Command("git", "diff", "--exit-code", "e78529bfdd844a4ff41138ac122022302435cab6", "--", "pkg", "cmd").CombinedOutput(); err != nil {
		panic("Inventory source differs from the recorded verified safety commit: " + string(result))
	}
	fset := token.NewFileSet()
	rows := []Row{}
	render := func(n ast.Node) string { var b bytes.Buffer; _ = format.Node(&b, fset, n); return b.String() }
	var add func(string, string, string, string, token.Pos, string, string)
	add = func(pkg, name, kind, sig string, pos token.Pos, desc, def string) {
		p := fset.Position(pos)
		rel, _ := filepath.Rel(root, p.Filename)
		page := "reference/rpc.md"
		if strings.HasPrefix(pkg, "cmd/") {
			page = "reference/cli.md"
		}
		test := "pkg/rpc/p2b_serialization_test.go"
		if pkg == "pkg/schema" {
			page = "reference/schema.md"
			test = "pkg/schema/schema_test.go"
		} else if pkg == "pkg/nodebridge" {
			page = "reference/nodebridge.md"
			test = "pkg/nodebridge/bridge_test.go"
		} else if strings.HasPrefix(pkg, "pkg/utils") {
			page = "reference/utilities.md"
			test = "pkg/utils/storage/storage_test.go"
		}
		rows = append(rows, Row{ID: pkg + ":" + name, Identifier: name, Package: pkg, Symbol: kind, Source: map[string]any{"file": rel, "line": p.Line}, Signature: sig, Allowed: []string{"See type/signature and native schema reference"}, Default: def, Required: "Go zero value unless configured; see required field table", Runtime: "Go1.27.4+; IPC Unix sockets require Unix", Documentation: page, Description: desc, Example: test, Coverage: "reference"})
	}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && !strings.HasPrefix(path, filepath.Join(root, "pkg")) && !strings.HasPrefix(path, filepath.Join(root, "cmd")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			panic(err)
		}
		pkg, _ := filepath.Rel(root, filepath.Dir(path))
		for _, decl := range file.Decls {
			switch n := decl.(type) {
			case *ast.FuncDecl:
				if !ast.IsExported(n.Name.Name) {
					continue
				}
				name := n.Name.Name
				if n.Recv != nil {
					name = strings.TrimPrefix(render(n.Recv.List[0].Type), "*") + "." + name
				}
				copy := *n
				copy.Body = nil
				copy.Doc = nil
				add(pkg, name, "function/method", render(&copy), n.Pos(), n.Doc.Text(), "No argument defaults; see signature")
			case *ast.GenDecl:
				for _, sp := range n.Specs {
					switch s := sp.(type) {
					case *ast.TypeSpec:
						if !ast.IsExported(s.Name.Name) {
							continue
						}
						copy := *s
						copy.Doc = nil
						copy.Comment = nil
						// Struct fields are inventoried separately; never render private engine fields.
						if _, ok := s.Type.(*ast.StructType); ok {
							copy.Type = &ast.StructType{Fields: &ast.FieldList{}}
						}
						add(pkg, s.Name.Name, "type", render(&copy), s.Pos(), n.Doc.Text()+s.Doc.Text(), "See constructor and exported field entries; zero value may require configuration")
						if st, ok := s.Type.(*ast.StructType); ok {
							for _, f := range st.Fields.List {
								for _, id := range f.Names {
									if ast.IsExported(id.Name) {
										add(pkg, s.Name.Name+"."+id.Name, "field", render(f.Type), f.Pos(), f.Doc.Text()+f.Comment.Text(), "Go zero value; runtime defaults in config/schema tables")
										if f.Tag != nil {
											rows[len(rows)-1].JSONTag = strings.Trim(f.Tag.Value, "`")
										}
									}
								}
							}
						}
					case *ast.ValueSpec:
						for i, id := range s.Names {
							if !ast.IsExported(id.Name) {
								continue
							}
							v := "Go zero value"
							if i < len(s.Values) {
								v = render(s.Values[i])
							}
							t := "inferred Go type"
							if s.Type != nil {
								t = render(s.Type)
							} else if n.Tok == token.CONST {
								if strings.HasPrefix(v, "\"") {
									t = "untyped string constant"
								} else {
									t = "untyped integer constant"
								}
							} else if id.Name == "DefaultEngine" {
								t = "*Engine (inferred from New)"
							}
							add(pkg, id.Name, "constant/variable", t, s.Pos(), n.Doc.Text()+s.Doc.Text(), v)
						}
					}
				}
			}
		}
		return nil
	})
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	out := map[string]any{"schemaVersion": 1, "sourceCommit": "e78529bfdd844a4ff41138ac122022302435cab6", "generation": "Go AST exported pkg declarations, methods, fields; runtime defaults supplemented in reference tables", "entries": rows}
	b, _ := json.MarshalIndent(out, "", "  ")
	_ = os.MkdirAll("docs/reference", 0755)
	_ = os.WriteFile("docs/reference/api-inventory.json", append(b, '\n'), 0644)
	fmt.Println(len(rows), "Go public declaration/method/field records")
}
