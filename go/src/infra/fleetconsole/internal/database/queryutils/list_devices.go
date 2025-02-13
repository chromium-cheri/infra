// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package queryutils

import (
	"infra/fleetconsole/internal/utils"
)

func BuildListDevicesQuery(offset int, pageSize int, filter string, orderby string) (*Query, error) {
	q, err := NewQueryBuilder(DevicesTable).WithSelectClause("").WithFromClause(
		"").WithOffsetPagination(offset, pageSize).WithWhereClause(filter)
	if err != nil {
		return nil, utils.InvalidFilterError(err)
	}
	q, err = q.WithOrderByClause(orderby, "id")
	if err != nil {
		return nil, utils.InvalidOrderByError(err)
	}

	return q.Build(), nil
}
