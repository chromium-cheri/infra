// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package astloader_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	astloader "infra/cros/cmd/cros-ast/internal/ast-loader"
	"testing"
)

func TestManualLoaderGetsCorrectAST(t *testing.T) {
	srcpath := "fake/path/src.go"
	src := `// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fake

import (
	"log"
)

func main() {
	log.Println("Hello Test!")
}
`
	loader := astloader.NewManualLoader()
	loader.AddSrc(srcpath, src)

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		t.Error(err)
	}

	loadedFSet, loadedFile, err := loader.GetAST(srcpath)
	if err != nil {
		t.Error(err)
	}

	if !compareASTs(t, file, loadedFile, fset, loadedFSet) {
		t.Errorf("Loaded file's AST did not match request AST")
	}
}

func TestManualLoaderWalksThroughEachAST(t *testing.T) {
	srcpath := "fake/path/src.go"
	src := `// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fake

import (
	"log"
)

func main() {
	log.Println("Hello Test!")
}
`
	loader := astloader.NewManualLoader()
	loader.AddSrc(srcpath+"1", src)
	loader.AddSrc(srcpath+"2", src)
	loader.AddSrc(srcpath+"3", src)

	expected := []string{srcpath + "1", srcpath + "2", srcpath + "3"}
	visited := map[string]struct{}{}

	loader.WalkASTs(func(path string, fset *token.FileSet, file *ast.File) {
		visited[path] = struct{}{}
	})

	for _, expect := range expected {
		if _, ok := visited[expect]; !ok {
			t.Errorf("Expected %s but wasn't found", expect)
		}
	}
	if len(visited) != len(expected) {
		t.Errorf("Mismatch between length of expected asts and visited asts")
	}
}

func compareASTs(t *testing.T, a1, a2 *ast.File, f1, f2 *token.FileSet) bool {
	buf1 := bytes.NewBuffer(nil)
	buf2 := bytes.NewBuffer(nil)

	printConf := &printer.Config{}

	if err := printConf.Fprint(buf1, f1, a1); err != nil {
		t.Error(err)
	}
	if err := printConf.Fprint(buf2, f2, a2); err != nil {
		t.Error(err)
	}

	if string(buf1.Bytes()) == string(buf2.Bytes()) {
		return true
	}
	return false
}
