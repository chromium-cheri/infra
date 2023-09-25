// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package astloader

import (
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type FileLoader struct {
	ASTLoader

	rootDir string
}

func NewFileLoader(rootDir string) *FileLoader {
	return &FileLoader{
		rootDir: rootDir,
	}
}

func (loader *FileLoader) GetAST(path string) (*token.FileSet, *ast.File, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filepath.Join(loader.rootDir, path), nil, 0)
	if err != nil {
		return nil, nil, err
	}
	return fset, file, nil
}

func (loader *FileLoader) WalkASTs(call func(path string, fset *token.FileSet, file *ast.File)) {
	filepath.WalkDir(loader.rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			log.Fatalf(err.Error())
		}
		if d.IsDir() {
		} else {
			if filepath.Ext(d.Name()) == ".go" {
				packagePath := strings.ReplaceAll(path, loader.rootDir, "")
				fset, file, _ := loader.GetAST(packagePath)
				call(packagePath, fset, file)
			}
		}
		return nil
	})
}
