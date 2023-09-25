// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package astloader

import (
	"go/ast"
	"go/token"
)

type ASTLoader interface {
	GetAST(string) (*token.FileSet, *ast.File, error)
	WalkASTs(func(path string, fset *token.FileSet, file *ast.File))
}
