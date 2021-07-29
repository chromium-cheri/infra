// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package filterexp

import (
	"fmt"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func ApplyConditions(q *datastore.Query, e []Expression) (*datastore.Query, error) {
	if e == nil {
		return q, nil
	}
	conjuncts := e

	for _, expr := range conjuncts {
		if err := validateComparison(expr); err != nil {
			return nil, errors.Annotate(err, "apply conditions").Err()
		}
		appl, ok := expr.(*Application)
		if !ok {
			return nil, errors.New("apply conditions: expression is not application")
		}

		fieldExpr, ok := appl.Tail[0].(*Identifier)
		if !ok {
			return nil, errors.New("apply conditions: field is not identifier")
		}
		field := fieldExpr.Value

		valueExpr, ok := appl.Tail[1].(*Constant)
		if !ok {
			return nil, errors.New("apply conditions: value is not constant")
		}
		value := valueExpr.Value

		switch appl.Head {
		case "_==_":
			q = q.Eq(field, value)
		default:
			return nil, errors.New("unexpected error")
		}
	}

	return q, nil
}

func validateComparison(e Expression) error {
	if e == nil {
		return errors.New("validate comparison: expression is nil")
	}
	if k := e.GetKind(); k != ApplicationKind {
		return fmt.Errorf("validate comparison: expression has wrong kind %q", k)
	}
	if !Comparisons[e.(*Application).Head] {
		return fmt.Errorf("validate comparison: expression is headed by %q not comparison", e.(*Application).Head)
	}
	if len(e.(*Application).Tail) != 2 {
		return fmt.Errorf("validate comparison: expression has wrong number of arguments %d", len(e.(*Application).Tail))
	}
	lhs := e.(*Application).Tail[0]
	rhs := e.(*Application).Tail[1]
	if k := lhs.GetKind(); k != IdentifierKind {
		return fmt.Errorf("validate comparison: LHS has wrong kind %q", k)
	}
	if k := rhs.GetKind(); k != ConstantKind {
		return fmt.Errorf("validate comparison: RHS has wrong kind %q", k)
	}
	return nil
}
