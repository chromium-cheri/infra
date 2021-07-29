// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastorequery

import (
	"fmt"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"

	"infra/cros/karte/internal/filterexp/expression"
)

func ApplyConditions(q *datastore.Query, e *expression.Expression) (*datastore.Query, error) {
	if e == nil {
		return q, nil
	}
	var conjuncts []*expression.Expression
	if e.Head != "and" {
		conjuncts = []*expression.Expression{e}
	} else {
		for _, item := range e.Tail {
			conjuncts = append(conjuncts, item)
		}
	}

	for _, expr := range conjuncts {
		if err := validateComparison(expr); err != nil {
			return nil, errors.Annotate(err, "apply conditions").Err()
		}
		fieldName := expr.Tail[0].Tail[0].Symbol
		value := expr.Tail[1].Constant
		switch expr.Head {
		case "_==_":
			q = q.Eq(fieldName, value)
		default:
			return nil, errors.New("unexpected error")
		}
	}

	return q, nil
}

func validateComparison(e *expression.Expression) error {
	if e == nil {
		return errors.New("validate comparison: expression is nil")
	}
	if k := e.GetKind(); k != expression.ApplicationKind {
		return fmt.Errorf("validate comparison: expression has wrong kind %q", expression.KindRepr[k])
	}
	if !expression.Comparisons[e.Head] {
		return fmt.Errorf("validate comparison: expression is headed by %q not comparison", e.Head)
	}
	if len(e.Tail) != 2 {
		return fmt.Errorf("validate comparison: expression has wrong number of arguments %d", len(e.Tail))
	}
	lhs := e.Tail[0]
	rhs := e.Tail[1]
	if k := lhs.GetKind(); k != expression.ApplicationKind {
		return fmt.Errorf("validate comparison: LHS has wrong kind %q", expression.KindRepr[k])
	}
	if lhs.Head != "read" {
		return errors.New("validate comparison: LHS is not a variable read")
	}
	if len(lhs.Tail) != 1 {
		return fmt.Errorf("validate comparison: LHS has wrong length %d", len(lhs.Tail))
	}
	sym := lhs.Tail[0]
	if k := sym.GetKind(); k != expression.SymbolKind {
		return fmt.Errorf("validate comparion: LHS has wrong kind %q", expression.KindRepr[k])
	}
	if k := rhs.GetKind(); k != expression.ConstantKind {
		return fmt.Errorf("validate comparison: RHS has wrong kind %q", expression.KindRepr[k])
	}
	return nil
}
