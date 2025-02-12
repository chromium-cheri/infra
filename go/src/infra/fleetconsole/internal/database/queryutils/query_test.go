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

func TestQueryBuilder(t *testing.T) {
	ftt.Run("QueryBuilder", t, func(t *ftt.Test) {
		table := NewTableBuilder("Devices").WithColumns(
			NewColumn("id").Build(),
			NewColumn("dut_state").Build(),
			NewColumn("dut_name").Build(),
			NewColumn("labels").WithColumnType(ColumnTypeJSONB).WithJSONFullPath(func(fields ...string) []string {
				pathComponents := []string{"labels"}
				pathComponents = append(pathComponents, fields...)
				pathComponents = append(pathComponents, "values")
				return pathComponents
			}).Build(),
		).Build()

		t.Run("default query builder", func(t *ftt.Test) {
			q := NewQueryBuilder(table).WithSelectClause("").WithFromClause("").Build()
			assert.Loosely(t, q.Parameters, should.HaveLength(0))
			assert.Loosely(t, q.Statement, should.Equal("SELECT id, dut_state, dut_name, labels\nFROM \"Devices\"\n\n\n;"))
		})
		t.Run("custom select", func(t *ftt.Test) {
			q := NewQueryBuilder(table).WithSelectClause("SELECT id").WithFromClause("").Build()
			assert.Loosely(t, q.Parameters, should.HaveLength(0))
			assert.Loosely(t, q.Statement, should.Equal("SELECT id\nFROM \"Devices\"\n\n\n;"))
		})
		t.Run("with pagination", func(t *ftt.Test) {
			q := NewQueryBuilder(table).WithSelectClause("").WithFromClause("").WithOffsetPagination(20, 10).Build()
			assert.Loosely(t, q.Parameters, should.HaveLength(0))
			assert.Loosely(t, q.Statement, should.Equal("SELECT id, dut_state, dut_name, labels\nFROM \"Devices\"\n\n\nLIMIT 11\nOFFSET 20;"))
		})
		t.Run("query query with all clauses", func(t *ftt.Test) {
			builder := NewQueryBuilder(table).WithSelectClause("").WithFromClause("").WithOffsetPagination(20, 10)
			builder, err := builder.WithWhereClause("dut_state = available")
			assert.Loosely(t, err, should.BeNil)
			builder, err = builder.WithOrderByClause("id desc", "")
			assert.Loosely(t, err, should.BeNil)
			q := builder.Build()
			assert.Loosely(t, q.Parameters, should.Match([]any{
				"available",
			}))
			assert.Loosely(t, q.Statement, should.Equal("SELECT id, dut_state, dut_name, labels\nFROM \"Devices\"\nWHERE (dut_state = $1)\nORDER BY id DESC\nLIMIT 11\nOFFSET 20;"))
		})
	})
}
