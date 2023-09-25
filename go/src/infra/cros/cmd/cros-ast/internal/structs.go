// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package internal

import (
	"go/ast"
	"go/token"
	"strings"
)

type PackageTree struct {
	Name        string
	SubPackages map[string]*PackageTree

	Files     map[string]*File
	Functions map[string]*Function
	Constants map[string]*Constant
}

type File struct {
	// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package          *PackageTree
	Path             string
	PublicFunctions  map[string]*Function
	PrivateFunctions map[string]*Function
	PublicConstants  map[string]*Constant
	PrivateConstants map[string]*Constant
	Imports          map[string]*Import
}

type Function struct {
	File    *File
	Visited bool
	HW      bool
}

type Constant struct {
	File  *File
	Name  string
	Value string
}

type Import struct {
	Identifier string
	Path       string
}

func NewPackageTree(name string) *PackageTree {
	return &PackageTree{
		Name:        name,
		SubPackages: map[string]*PackageTree{},
		Files:       map[string]*File{},
		Functions:   map[string]*Function{},
		Constants:   map[string]*Constant{},
	}
}

func NewFile(packageTree *PackageTree, path string) *File {
	return &File{
		Package:          packageTree,
		Path:             path,
		PublicFunctions:  map[string]*Function{},
		PrivateFunctions: map[string]*Function{},
		PublicConstants:  map[string]*Constant{},
		PrivateConstants: map[string]*Constant{},
		Imports:          map[string]*Import{},
	}
}

func NewFunction(file *File) *Function {
	return &Function{
		File:    file,
		Visited: false,
		HW:      false,
	}
}

func NewConstants(file *File, untypedSpec ast.Spec) []*Constant {
	constants := []*Constant{}
	switch spec := untypedSpec.(type) {
	case *ast.ValueSpec:
		if len(spec.Names) != len(spec.Values) {
			return nil
		}
		for i := 0; i < len(spec.Names); i++ {
			constants = append(constants, &Constant{
				File:  file,
				Name:  spec.Names[i].Name,
				Value: exprToString(spec.Values[i]),
			})
		}
	default:
		return nil
	}

	return constants
}

func NewImport(file *File, untypedSpec ast.Spec) *Import {
	switch spec := untypedSpec.(type) {
	case *ast.ImportSpec:
		path := exprToString(spec.Path)
		identifier := ""
		if spec.Name == nil {
			parts := strings.Split(path, "/")
			identifier = parts[len(parts)-1]
		} else {
			identifier = spec.Name.Name
		}
		return &Import{
			Identifier: identifier,
			Path:       path,
		}
	default:
		return nil
	}
}

func exprToString(untypedExpr ast.Expr) string {
	switch expr := untypedExpr.(type) {
	case *ast.BasicLit:
		if expr.Kind == token.STRING {
			return expr.Value[1 : len(expr.Value)-1]
		} else {
			return expr.Value
		}
	default:
		return ""
	}
}
