// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package util contains common utility functions.
package util

import (
	"fmt"
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

// TestPrependString tests PrependString.
func TestPrependString(t *testing.T) {
	t.Parallel()
	for i, tc := range []struct {
		newElem        string
		arr            []string
		expectedResult []string
	}{
		{"foo", []string{}, []string{"foo"}},
		{"foo", []string{"bar", "baz"}, []string{"foo", "bar", "baz"}},
	} {
		t.Run(fmt.Sprintf(`case %d`, i), func(t *testing.T) {
			actualResult := PrependString(tc.newElem, tc.arr)
			assert.That(t, actualResult, should.Match(tc.expectedResult))
		})
	}
}
