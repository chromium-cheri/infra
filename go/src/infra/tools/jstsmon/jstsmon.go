package main

import (
	"flag"
	"fmt"
	"go/ast"
	//"go/format"
	"go/parser"
	"go/token"
)

func main() {
	flag.Parse()
	src := `
package handler

import (
	"go.chromium.org/luci/common/tsmon/metric"
)

var (
	testCounter1 = metric.NewCounter("frontend/counter_test1", "Counter test1", nil)
	testCounter2 = metric.NewCounter("frontend/counter_test2", "Counter test2", nil)
)

var (
	test = "bar"
	testCounter3 = metric.NewCounter("frontend/counter_test3", "Counter test3", nil)
)


var testCounter4= metric.NewCounter("frontend/counter_test4", "Counter test4", nil)

func foo() {
}
`

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "renamethis.go", src, parser.ParseComments)
	if err != nil {
		panic(err)
	}

	for _, decl := range f.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
			for _, spec := range gen.Specs {
				switch spec.(type) {
				case *ast.ValueSpec:
					spec := spec.(*ast.ValueSpec)
					for _, id := range spec.Names {
						fmt.Printf("Var %s: %+v\n", id.Name, id.Obj.Decl.(*ast.ValueSpec).Values[0])
					}
					//fmt.Printf("decl: %+v\ngen: %+v\n", decl, gen)
				}
			}
		}
	}
}
