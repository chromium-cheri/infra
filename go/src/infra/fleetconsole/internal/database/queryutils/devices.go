// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package queryutils

var DevicesTable = NewTableBuilder("Devices").WithColumns(
	NewColumn("id").Build(),
	NewColumn("dut_id").Build(),
	NewColumn("host").Build(),
	NewColumn("port").Build(),
	NewColumn("type").Build(),
	NewColumn("state").Build(),
	NewColumn("labels").WithColumnType(ColumnTypeJSONB).WithJSONFullPath(func(fields ...string) []string {
		pathComponents := []string{"labels"}
		pathComponents = append(pathComponents, fields...)
		pathComponents = append(pathComponents, "values")
		return pathComponents
	}).Build(),
).Build()
