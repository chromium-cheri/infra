// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package antipattern

import (
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestSmoke(t *testing.T) {
	t.Parallel()
	SetGlobal("a", "w")
	v, ok := GetGlobalT[string]("a")
	assert.That(t, ok, should.BeTrue)
	assert.That(t, v, should.Equal("w"))
	z, ok := GetGlobalT[int]("a")
	assert.That(t, ok, should.BeFalse)
	assert.That(t, z, should.Equal(0))
}
