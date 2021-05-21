// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crosgrep

import (
	"context"
	"strings"

	"cloud.google.com/go/bigquery"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/api/iterator"
)

// GetRowIterator returns a row iterator from a sql query.
func GetRowIterator(ctx context.Context, client *bigquery.Client, sql string) (*bigquery.RowIterator, error) {
	logging.Debugf(ctx, "GetRowIterator %20s\n", strings.ReplaceAll(sql, "\n", "\t"))
	q := client.Query(sql)
	it, err := q.Read(ctx)
	return it, errors.Annotate(err, "get iterator").Err()
}

// GetSwarmingTasks gets a list of swarming tasks in an arbitrary manner.
func GetSwarmingTasks(ctx context.Context, client *bigquery.Client) (*bigquery.RowIterator, error) {
	logging.Debugf(ctx, "GetSwarmingTasks\n")
	if client == nil {
		panic("client cannot be nil")
	}
	it, err := GetRowIterator(ctx, client, listAllSwarmingTasks)
	return it, errors.Annotate(err, "get iterator").Err()
}

// ExtractNValues extracts N values from a sql query.
func ExtractNValues(ctx context.Context, client *bigquery.Client, n int) ([][]bigquery.Value, error) {
	if client == nil {
		panic("client cannot be nil")
	}
	if n <= 0 {
		panic("Invalid non-positive argument to ExtractNValues")
	}
	var out [][]bigquery.Value
	it, err := GetSwarmingTasks(ctx, client)
	if err != nil {
		return nil, errors.Annotate(err, "getting tasks").Err()
	}
	for i := 1; i <= n; i++ {
		logging.Debugf(ctx, "Reading one item\n")
		var item []bigquery.Value
		err := it.Next(&item)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, errors.Annotate(err, "reading value").Err()
		}
		out = append(out, item)
	}
	return out, nil
}
