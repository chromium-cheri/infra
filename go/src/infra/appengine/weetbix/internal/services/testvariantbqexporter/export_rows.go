// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testvariantbqexporter

import (
	"context"
	"fmt"
	"net/http"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/option"

	"go.chromium.org/luci/common/bq"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/realms"
	"go.chromium.org/luci/server/caching"

	"infra/appengine/weetbix/internal/bqutil"
	pb "infra/appengine/weetbix/proto/v1"
)

const batchSize = 1000

// schemaApplyer ensures BQ schema matches the row proto definitions.
var schemaApplyer = bq.NewSchemaApplyer(caching.RegisterLRUCache(50))

// BQExporter exports test variant rows to the dedicated table.
type BQExporter struct {
	Realm        string
	CloudProject string
	Dataset      string
	Table        string

	TimeRange *pb.TimeRange

	client *bigquery.Client
}

func (b *BQExporter) createBQClient(ctx context.Context) error {
	project, _ := realms.Split(b.Realm)
	tr, err := auth.GetRPCTransport(ctx, auth.AsProject, auth.WithProject(project), auth.WithScopes(bigquery.Scope))
	if err != nil {
		return err
	}

	b.client, err = bigquery.NewClient(ctx, b.CloudProject, option.WithHTTPClient(&http.Client{
		Transport: tr,
	}))
	return err
}

func (b *BQExporter) generateRows(ctx context.Context) ([]*bq.Row, error) {
	return nil, fmt.Errorf("not implemented")
}

func (b *BQExporter) ExportRows(ctx context.Context) error {
	err := b.createBQClient(ctx)
	if err != nil {
		return err
	}

	table := b.client.Dataset(b.Dataset).Table(b.Table)
	if err := schemaApplyer.EnsureTable(ctx, table, tableMetadata); err != nil {
		return errors.Annotate(err, "ensuring clustered failures table in dataset %q", b.Dataset).Err()
	}

	rows, err := b.generateRows(ctx)
	if err != nil {
		return err
	}

	inserter := bqutil.NewInserter(table, batchSize)
	if err = inserter.Put(ctx, rows); err != nil {
		return errors.Annotate(err, "inserting analyzed test variants").Err()
	}
	return nil
}
