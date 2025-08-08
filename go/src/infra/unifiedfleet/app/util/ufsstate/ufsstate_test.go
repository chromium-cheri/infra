// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ufsstate

import (
	"testing"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
)

func TestUFSStateCoverage(t *testing.T) {
	ftt.Run("test the ufs state mapping covers all UFS state enum", t, func(t *ftt.Test) {
		got := make(map[string]bool, len(StrToUFSState))
		for _, v := range StrToUFSState {
			got[v] = true
		}
		for l := range ufspb.State_value {
			if l == ufspb.State_STATE_UNSPECIFIED.String() {
				continue
			}
			_, ok := got[l]
			assert.Loosely(t, ok, should.BeTrue)
		}
	})

	ftt.Run("test the ufs state mapping doesn't cover any non-UFS state enum", t, func(t *ftt.Test) {
		for _, v := range StrToUFSState {
			_, ok := ufspb.State_value[v]
			assert.Loosely(t, ok, should.BeTrue)
		}
	})
}
