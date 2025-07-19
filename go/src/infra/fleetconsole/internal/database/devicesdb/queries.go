// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicesdb

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
	"go.chromium.org/infra/fleetconsole/internal/utils"
)

func buildListDevicesQuery(ctx context.Context, offset, pageSize int, filter, orderby string, ids []string, realms []string) (*queryutils.Query, error) {
	q, err := queryutils.NewQueryBuilder(DevicesTable).WithSelectAllClause(RealmColumn).WithFromClause().WithSpecificIdsFilter(ids).WithWhereClause(filter, nil)
	if err != nil {
		return nil, utils.InvalidFilterError(err)
	}

	if pageSize > 0 {
		q = q.WithOffsetPagination(offset, pageSize)
	}

	// As aip132 parser doesn't allow "-" in the identifiers
	// we need to add quotation marks for the dynamic labels as they may have it.
	re := regexp.MustCompile(`labels\.([^\s]+)`)
	orderby = re.ReplaceAllString(orderby, "labels.`$1`")

	q, err = q.WithOrderByClause(orderby, "id")
	if err != nil {
		return nil, utils.InvalidOrderByError(err)
	}

	return q.Build(realms)
}

func buildGetColumnQuery(ctx context.Context, distinct bool, column *queryutils.Column, realms []string) (*queryutils.Query, error) {
	q, _ := queryutils.NewQueryBuilder(DevicesTable).WithSelectClause(distinct, column).WithFromClause().Build(realms)
	return q, nil
}

// buildGetUnnestedLabelsQuery constructs a query to retrieve all unique label keys and their possible values.
//
// This function uses a raw SQL query with PostgreSQL's JSONB functions (`jsonb_each` and `jsonb_array_elements_text`)
// to unnest the labels on the database side. This approach is significantly more performant than fetching the entire
// JSONB object for each device and processing it in the application. By offloading the JSON parsing and extraction
// to the database, we minimize data transfer and reduce the computational load on the application server.
func buildGetUnnestedLabelsQuery(ctx context.Context, realms []string) (*queryutils.Query, error) {
	statement := `
	SELECT
		key,
		value
	FROM
		"Devices",
		jsonb_each(labels) AS t(key, value_obj),
		jsonb_array_elements_text(value_obj->'Values') as value
	`
	params := make([]interface{}, len(realms))
	for i, v := range realms {
		params[i] = v
	}

	if len(realms) > 0 {
		placeholders := make([]string, len(realms))
		for i := range realms {
			placeholders[i] = fmt.Sprintf("$%d", i+1)
		}
		statement += fmt.Sprintf(" WHERE (realm IN (%s) OR realm IS NULL)", strings.Join(placeholders, ","))
	}

	return &queryutils.Query{
		Statement:  statement,
		Parameters: params,
	}, nil
}

func buildCountDevicesQuery(ctx context.Context, filter string, realms []string) (*queryutils.Query, error) {
	q, err := queryutils.NewQueryBuilder(DevicesTable).WithRawSelectClause(`SELECT
		COUNT(*) AS total,
		COUNT(CASE WHEN state = 'DEVICE_STATE_LEASED' THEN 1 ELSE NULL END) AS leased,
		COUNT(CASE WHEN state = 'DEVICE_STATE_AVAILABLE' THEN 1 ELSE NULL END) AS available,
		COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'ready' THEN 1 ELSE NULL END) AS ready,
		COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'needs_manual_repair' THEN 1 ELSE NULL END) AS needs_manual_repair,
		COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'needs_repair' THEN 1 ELSE NULL END) AS needs_repair,
		COUNT(CASE WHEN labels -> 'dut_state' -> 'Values' ? 'repair_failed' THEN 1 ELSE NULL END) AS repair_failed`).WithFromClause().WithWhereClause(filter, nil)
	if err != nil {
		return nil, utils.InvalidFilterError(err)
	}

	return q.Build(realms)
}
