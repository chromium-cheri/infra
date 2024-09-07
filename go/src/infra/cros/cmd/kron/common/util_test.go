// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestFindFactors15(t *testing.T) {
	expected := []int{
		15, 5, 3, 1,
	}
	factors := FindFactors(15)

	assert.That(t, factors, should.Match(expected))
}

func TestFindFactors73(t *testing.T) {
	expected := []int{
		73, 1,
	}
	factors := FindFactors(73)

	assert.That(t, factors, should.Match(expected))
}

func TestFindFactors42(t *testing.T) {
	expected := []int{
		42, 21, 14, 7, 6, 3, 2, 1,
	}
	factors := FindFactors(42)

	assert.That(t, factors, should.Match(expected))
}
