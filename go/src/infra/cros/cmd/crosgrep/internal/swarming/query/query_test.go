// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package query

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestQueryMakerSmokeTest creates a queryMaker, instantiates a query, passes it a do-nothing
// normalizer and confirms that the output is what we expect.
func TestQueryMakerSmokeTest(t *testing.T) {
	bg := context.Background()
	qm := NewQueryMaker("a", "b")
	q := qm(nil).(*TemplateQuery)
	if err := q.Bind(bg, fakeNormalizer(7)); err != nil {
		t.Error(err)
	}
	if diff := cmp.Diff("b", q.instantiatedQuery); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// FakeNormalizer trivially implements the normalizer interface.
type fakeNormalizer int

// Normalize is trivial and always succeeds.
func (n fakeNormalizer) Normalize() error {
	return nil
}
