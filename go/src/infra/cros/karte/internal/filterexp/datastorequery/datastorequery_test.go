// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastorequery

import (
	"testing"

	"infra/cros/karte/internal/filterexp/expression"
)

func TestValidateComparison(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		input *expression.Expression
		ok    bool
	}{
		{
			"nil",
			nil,
			false,
		},
		{
			"constant",
			expression.NewConstant(4),
			false,
		},
		{
			"valid comparison",
			expression.NewCall(
				"_==_",
				expression.NewIdentifier("a"),
				expression.NewConstant(4),
			),
			true,
		},
		{
			"reversed comparison",
			expression.NewCall(
				"_==_",
				expression.NewConstant(4),
				expression.NewIdentifier("a"),
			),
			false,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateComparison(tt.input)
			if tt.ok {
				if err != nil {
					t.Errorf("unexpected error: %s", err)
				}
			} else {
				if err == nil {
					t.Errorf("expected error to not be nil")
				}
			}
		})
	}
}
