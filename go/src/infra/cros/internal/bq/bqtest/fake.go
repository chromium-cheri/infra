// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//
// Package bqtest provides test doubles for the bq package.
package bqtest

import (
	"context"
	"infra/cros/internal/bq"

	"cloud.google.com/go/bigquery"
)

type fakeClient struct {
	rows []map[string]bigquery.Value
}

// NewFakeClient returns a bq.Client that always returns rows.
func NewFakeClient(rows []map[string]bigquery.Value) bq.Client {
	return &fakeClient{rows: rows}
}

func (c *fakeClient) RunQuery(ctx context.Context, q string, parameters []bigquery.QueryParameter) ([]map[string]bigquery.Value, error) {
	return c.rows, nil
}
