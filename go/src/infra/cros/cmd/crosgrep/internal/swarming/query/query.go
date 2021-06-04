// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package query

import (
	"context"
	"text/template"

	"cloud.google.com/go/bigquery"
	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/crosgrep/internal/swarming/utils"
)

// Normalizer is an interface for types that can supply default arguments
// and validate themselves. Its intended use case is structs of parameters.
type Normalizer interface {
	Normalize() error
}

// Query is a BigQuery query that accepts a struct of parameters and returns a result set.
type Query interface {
	SetClient(client *bigquery.Client)
	Copy() Query
	Bind(ctx context.Context, params Normalizer) error
	Iterator(ctx context.Context) (*bigquery.RowIterator, error)
}

// QueryMaker is a local alias for functions that take a client and return a query associated
// with that client.
type queryMaker = func(client *bigquery.Client) Query

// TemplateQuery is a query based on the text/template package.
type TemplateQuery struct {
	bqClient          *bigquery.Client
	template          *template.Template
	instantiatedQuery string
}

// SetClient sets the client.
func (q *TemplateQuery) SetClient(client *bigquery.Client) {
	q.bqClient = client
}

// Copy produces a new query pointing at the same template.
func (q *TemplateQuery) Copy() Query {
	return &TemplateQuery{
		bqClient:          q.bqClient,
		template:          q.template,
		instantiatedQuery: q.instantiatedQuery,
	}
}

// Bind supplies parameters to the template and saves the query as a string.
func (q *TemplateQuery) Bind(ctx context.Context, params Normalizer) error {
	if err := params.Normalize(); err != nil {
		return err
	}
	sql, err := utils.TemplateToString(q.template, params)
	if err != nil {
		return err
	}
	q.instantiatedQuery = sql
	return nil
}

// Iterator returns a BigQuery iterator containing the results of a query.
func (q *TemplateQuery) Iterator(ctx context.Context) (*bigquery.RowIterator, error) {
	query := q.bqClient.Query(q.instantiatedQuery)
	it, err := query.Read(ctx)
	return it, errors.Annotate(err, "get iterator").Err()
}

// NewQueryMaker takes a human-readable name for a text/template and the body of a text/template
// and produces a function which accepts a BigQuery client and makes a query.
func NewQueryMaker(name string, body string) queryMaker {
	baseQuery := &TemplateQuery{
		bqClient:          nil,
		template:          template.Must(template.New(name).Parse(utils.TmplPreamble + body)),
		instantiatedQuery: "",
	}
	return func(client *bigquery.Client) Query {
		newQuery := baseQuery.Copy()
		newQuery.SetClient(client)
		return newQuery
	}
}
