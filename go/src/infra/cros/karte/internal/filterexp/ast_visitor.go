// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package filterexp

import (
	exprpb "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
)

const (
	UnknownKind       = ""
	ConstKind         = "ConstKind"
	IdentKind         = "IdentKind"
	SelectKind        = "SelectKind"
	CallKind          = "CallKind"
	ListKind          = "ListKind"
	StructKind        = "StructKind"
	ComprehensionKind = "ComprehensionKind"
)

func GetKind(e *exprpb.Expr) string {
	if e == nil {
		return UnknownKind
	}
	switch e.GetExprKind().(type) {
	case *exprpb.Expr_ConstExpr:
		return ConstKind
	case *exprpb.Expr_IdentExpr:
		return IdentKind
	case *exprpb.Expr_SelectExpr:
		return SelectKind
	case *exprpb.Expr_ListExpr:
		return ListKind
	case *exprpb.Expr_CallExpr:
		return CallKind
	case *exprpb.Expr_StructExpr:
		return StructKind
	case *exprpb.Expr_ComprehensionExpr:
		return ComprehensionKind
	}
	return UnknownKind
}

func ConstExpr(e *exprpb.Expr) *exprpb.Constant {
	out, ok := e.GetExprKind().(*exprpb.Expr_ConstExpr)
	if !ok {
		return nil
	}
	return out.ConstExpr
}

func IdentExpr(e *exprpb.Expr) *exprpb.Expr_Ident {
	out, ok := e.GetExprKind().(*exprpb.Expr_IdentExpr)
	if !ok {
		return nil
	}
	return out.IdentExpr
}

func SelectExpr(e *exprpb.Expr) *exprpb.Expr_Select {
	out, ok := e.GetExprKind().(*exprpb.Expr_SelectExpr)
	if !ok {
		return nil
	}
	return out.SelectExpr
}

func ListExpr(e *exprpb.Expr) *exprpb.Expr_CreateList {
	out, ok := e.GetExprKind().(*exprpb.Expr_ListExpr)
	if !ok {
		return nil
	}
	return out.ListExpr
}

func CallExpr(e *exprpb.Expr) *exprpb.Expr_Call {
	out, ok := e.GetExprKind().(*exprpb.Expr_CallExpr)
	if !ok {
		return nil
	}
	return out.CallExpr
}

func StructExpr(e *exprpb.Expr) *exprpb.Expr_CreateStruct {
	out, ok := e.GetExprKind().(*exprpb.Expr_StructExpr)
	if !ok {
		return nil
	}
	return out.StructExpr
}

func ComprehensionExpr(e *exprpb.Expr) *exprpb.Expr_Comprehension {
	out, ok := e.GetExprKind().(*exprpb.Expr_ComprehensionExpr)
	if !ok {
		return nil
	}
	return out.ComprehensionExpr
}
