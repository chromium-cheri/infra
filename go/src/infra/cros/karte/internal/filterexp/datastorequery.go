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
		r, err := validateComparison(expr)
		if err != nil {
			return nil, errors.Annotate(err, "apply conditions").Err()
		}

		switch r.comparator {
		case "_==_":
			q = q.Eq(r.field, r.value)
		default:
			return nil, fmt.Errorf("apply conditions: comparator %q not yet implemented", r.comparator)
		}
	}

	return q, nil
}

type comparisonParseResult struct {
	comparator string
	field      string
	// Supported types: string
	value interface{}
}

func validateComparison(e Expression) (*comparisonParseResult, error) {
	if e == nil {
		return nil, errors.New("validate comparison: expression is nil")
	}

	appl, ok := e.(*Application)
	if !ok {
		return nil, errors.New("validate comparison: expression is not application")
	}

	arity, err := appl.Arity()
	if err != nil {
		return nil, errors.Annotate(err, "validate comparison").Err()
	}

	if arity > 2 {
		return nil, fmt.Errorf("validate comparison: arity %d is too small", arity)
	}

	fieldExpr, ok := appl.Tail[0].(*Identifier)
	if !ok {
		return nil, errors.New("validate comparison: field is not identifier")
	}
	field := fieldExpr.Value

	valueExpr, ok := appl.Tail[1].(*Constant)
	if !ok {
		return nil, errors.New("validate comparison: value is not constant")
	}
	value := valueExpr.Value

	v, ok := value.(string)
	if !ok {
		return nil, errors.New("validate comparison: constant type not yet implemented")
	}

	return &comparisonParseResult{
		comparator: appl.Head,
		field:      field,
		value:      v,
	}, nil
}
