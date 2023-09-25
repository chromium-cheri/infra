// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package helpers

import (
	"go/ast"
	"log"
	"reflect"
)

func ExtractCallExprsFromFunc(decl *ast.FuncDecl) map[string]*ast.CallExpr {
	calls := map[string]*ast.CallExpr{}

	ast.Inspect(decl, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			call := ParseIdentityFromExpr(node.Fun)
			calls[call.ToString()] = node
			return false
		default:
			return true
		}
	})

	return calls
}

func ExtractFuncDeclsFromFile(file *ast.File) map[string]*ast.FuncDecl {
	decls := map[string]*ast.FuncDecl{}

	for _, untypedDecl := range file.Decls {
		switch decl := untypedDecl.(type) {
		case *ast.FuncDecl:
			functionName := decl.Name.Name
			receiver := ExtractFuncReceiver(decl)
			if receiver != "" {
				functionName = receiver + "." + functionName
			}
			decls[functionName] = decl
		default:
		}
	}

	return decls
}

func ExtractFuncReceiver(decl *ast.FuncDecl) string {
	ret := ""
	if decl.Recv != nil {
		for _, field := range decl.Recv.List {
			ast.Inspect(field.Type, func(n ast.Node) bool {
				switch typedNode := n.(type) {
				case *ast.Ident:
					ret = typedNode.Name
					return false
				default:
				}
				return true
			})
		}
	}
	return ret
}

func ExtractParamsForAddTestAndAddFixture(callExpr *ast.CallExpr) map[string]ast.Expr {
	params := make(map[string]ast.Expr)

	ast.Inspect(callExpr, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.KeyValueExpr:
			k, v := ExtractKeyValue(node)
			params[k] = v
			return false
		default:
		}
		return true
	})

	return params
}

func ExtractKeyValue(untypedExpr ast.Expr) (string, ast.Expr) {
	switch expr := untypedExpr.(type) {
	case *ast.KeyValueExpr:
		key, _ := ExtractKeyValue(expr.Key)
		return key, expr.Value
	case *ast.Ident:
		return expr.Name, nil
	default:
		log.Println("Unhandled expression:", reflect.TypeOf(expr))
	}
	return "", nil
}

func ExtractTestingParams(node ast.Expr) []map[string]ast.Expr {
	paramsList := []map[string]ast.Expr{}

	params := map[string]ast.Expr{}
	ast.Inspect(node, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CompositeLit:
			if len(params) > 0 {
				paramsList = append(paramsList, params)
			}
			params = map[string]ast.Expr{}
		case *ast.KeyValueExpr:
			k, v := ExtractKeyValue(node)
			params[k] = v
			return false
		default:
		}
		return true
	})
	paramsList = append(paramsList, params)

	return paramsList
}
