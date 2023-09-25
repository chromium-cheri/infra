// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package astloader

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

type ManualLoader struct {
	ASTLoader

	srcs map[string]string
}

func NewManualLoader() *ManualLoader {
	return &ManualLoader{
		srcs: map[string]string{},
	}
}

func (loader *ManualLoader) GetAST(filepath string) (*token.FileSet, *ast.File, error) {
	fset := token.NewFileSet()
	src, ok := loader.srcs[filepath]
	if !ok {
		return nil, nil, fmt.Errorf("File (%s) not found.", filepath)
	}
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, nil, err
	}
	return fset, file, nil
}

func (loader *ManualLoader) WalkASTs(call func(path string, fset *token.FileSet, file *ast.File)) {
	for filepath, _ := range loader.srcs {
		fset, file, _ := loader.GetAST(filepath)
		call(filepath, fset, file)
	}
}

func (loader *ManualLoader) AddSrc(path string, src string) {
	loader.srcs[path] = src
}
