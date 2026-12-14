// Command apisnap prints exported struct fields and tags (AST snapshot).
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	dirs := []string{".", "logx", "signal", "crc16"}
	var out []string
	for _, dir := range dirs {
		fset := token.NewFileSet()
		pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
			return !strings.HasSuffix(fi.Name(), "_test.go")
		}, 0)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		names := make([]string, 0, len(pkgs))
		for n := range pkgs {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, pn := range names {
			var types []string
			for _, f := range pkgs[pn].Files {
				ast.Inspect(f, func(n ast.Node) bool {
					ts, ok := n.(*ast.TypeSpec)
					if !ok || !ts.Name.IsExported() {
						return true
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						return true
					}
					var b bytes.Buffer
					fmt.Fprintf(&b, "PACKAGE %s\nTYPE %s struct\n", dir, ts.Name.Name)
					for _, fld := range st.Fields.List {
						var tb bytes.Buffer
						_ = printer.Fprint(&tb, fset, fld.Type)
						tag := ""
						if fld.Tag != nil {
							tag = " " + fld.Tag.Value
						}
						if len(fld.Names) == 0 {
							fmt.Fprintf(&b, "  (embedded) %s%s\n", tb.String(), tag)
						}
						for _, nm := range fld.Names {
							if !nm.IsExported() {
								continue
							}
							fmt.Fprintf(&b, "  %s %s%s\n", nm.Name, tb.String(), tag)
						}
					}
					types = append(types, b.String())
					return true
				})
			}
			sort.Strings(types)
			out = append(out, types...)
		}
	}
	_ = filepath.Base
	fmt.Print("xlog — AST-снимок полей и тегов (СГЕНЕРИРОВАНО tools/apisnap; DO NOT EDIT)\n\n")
	fmt.Print(strings.Join(out, "\n"))
}
