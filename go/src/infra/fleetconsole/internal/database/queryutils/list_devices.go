// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package queryutils

import (
	"go.chromium.org/luci/common/errors"
)

func BuildListDevicesQuery(offset int, pageSize int, filter string, orderby string) (*Query, error) {
	q, err := NewQueryBuilder(DevicesTable).WithSelectClause("").WithFromClause(
		"").WithOffsetPagination(offset, pageSize).WithWhereClause(filter)
	if err != nil {
		return nil, errors.Annotate(err, "ListDevices query building").Err()
	}
	q, err = q.WithOrderByClause(orderby, "id")
	if err != nil {
		return nil, errors.Annotate(err, "ListDevices query building").Err()
	}

	return q.Build(), nil
}
