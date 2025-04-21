// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testingtools

import (
	"testing"
)

func TestExampleExpectToFail(t *testing.T) {
	a := 1
	ExpectToFail(
		func(t testing.TB) {
			a = 2
			t.Fail()
			a = 3
		},
		t)
	Equivalent(t, a, 2)
}
