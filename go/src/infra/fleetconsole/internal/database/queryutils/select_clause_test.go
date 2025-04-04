// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package queryutils

import (
	"testing"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestSelectClauseBuilder(t *testing.T) {
	ftt.Run("SelectClauseBuilder", t, func(t *ftt.Test) {
		t.Run("SelectField", func(t *ftt.Test) {
			var fieldBinding any
			builder := Select("field", &fieldBinding)
			assert.Loosely(t, builder, should.Equal("SELECT field as v0"))
		})
		t.Run("CountAll", func(t *ftt.Test) {
			var field any
			fieldClauseBuilder := CountAll(&field)
			assert.Loosely(t, fieldClauseBuilder.fieldSelectClause, should.Equal("SELECT COUNT(*) AS v0"))
		})
		t.Run("CountWhereEquals", func(t *ftt.Test) {
			var field any
			fieldClauseBuilder := CountIf("field", &field).Equals("1")
			assert.Loosely(t, fieldClauseBuilder.fieldSelectClause, should.Equal("SELECT SUM(CASE WHEN field = \"1\" THEN 1 ELSE 0 END) AS v0"))
		})
	})
}
