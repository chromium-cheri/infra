// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//
// Package bq implements common BigQuery operations.
package bq

import (
	"context"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// Client runs queries on BigQuery.
//
// This is a thin wrapper around bigquery.Client to allow for test doubles.
type Client interface {
	// RunQuery runs a query with parameters and returns all the results. Each
	// row is returned as a map from column name to value for that column. See
	// https://pkg.go.dev/cloud.google.com/go/bigquery#RowIterator.Next for a
	// complete description.
	RunQuery(ctx context.Context, q string, parameters []bigquery.QueryParameter) ([]map[string]bigquery.Value, error)
}

func NewClient(ctx context.Context, projectID string, opts ...option.ClientOption) (Client, error) {
	b, err := bigquery.NewClient(ctx, projectID, opts...)
	if err != nil {
		return nil, err
	}

	return &prodClient{b: b}, nil
}

type prodClient struct {
	b *bigquery.Client
}

func (c *prodClient) RunQuery(ctx context.Context, q string, parameters []bigquery.QueryParameter) ([]map[string]bigquery.Value, error) {
	queryStruct := c.b.Query(q)
	queryStruct.Parameters = parameters
	it, err := queryStruct.Read(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]map[string]bigquery.Value, 0, it.TotalRows)
	for {
		var row map[string]bigquery.Value
		err = it.Next(row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		rows = append(rows, row)
	}

	return rows, nil
}
