// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package helpers

import (
	"go/ast"
	"go/token"
	"log"
	"reflect"
)

type SelectorDetail struct {
	Selector *SelectorDetail
	Identity string
}

func (sd *SelectorDetail) ToString() string {
	str := sd.Identity
	if sd.Selector != nil {
		str = sd.Selector.ToString() + "." + str
	}
	return str
}

func ParseIdentityFromExpr(untypedExpr ast.Expr) *SelectorDetail {
	selectorDetail := &SelectorDetail{}
	switch expr := untypedExpr.(type) {
	case *ast.CallExpr:
		return ParseIdentityFromExpr(expr.Fun)
	case *ast.SelectorExpr:
		selectorDetail.Selector = ParseIdentityFromExpr(expr.X)
		selectorDetail.Identity = expr.Sel.Name
	case *ast.Ident:
		selectorDetail.Identity = expr.Name
	case *ast.IndexExpr:
		return ParseIdentityFromExpr(expr.X)
	case *ast.FuncLit:
		return selectorDetail
	case *ast.ArrayType:
		return ParseIdentityFromExpr(expr.Elt)
	case *ast.TypeAssertExpr:
		return ParseIdentityFromExpr(expr.X)
	case *ast.ParenExpr:
		log.Fatal(expr.X)
	case *ast.BasicLit:
		if expr.Kind == token.STRING {
			selectorDetail.Identity = expr.Value[1 : len(expr.Value)-1]
		} else {
			selectorDetail.Identity = expr.Value
		}
	default:
		log.Fatal("Expected type:", reflect.TypeOf(ast.Ident{}), "|", reflect.TypeOf(ast.SelectorExpr{}), " Got type:", reflect.TypeOf(expr))
	}
	return selectorDetail
}
