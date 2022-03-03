// Copyright 2022 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package updater

import (
	"context"
	"net/http"

	"cloud.google.com/go/bigquery"
	"github.com/golang/protobuf/descriptor"
	desc "github.com/golang/protobuf/protoc-gen-go/descriptor"
	"golang.org/x/sync/errgroup"
	"google.golang.org/api/googleapi"
	"google.golang.org/protobuf/types/known/timestamppb"

	"go.chromium.org/luci/common/bq"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/proto/google/descutil"
	"go.chromium.org/luci/common/retry"
	"go.chromium.org/luci/common/retry/transient"

	"infra/tools/dirmd"
	dirmdpb "infra/tools/dirmd/proto"
	crospb "infra/tools/dirmd/proto/chromeos"
)

// Recommended rows per stream insert request.
// https://cloud.google.com/bigquery/quotas#streaming_inserts
const maxBatchRowCount = 500

// bqExport stream inserts metadata BigQuery rows to the provided table.
func (u *Updater) bqExport(ctx context.Context, mapping *dirmd.Mapping) error {
	if u.BqTable == nil {
		return nil
	}
	if err := ensureTable(ctx, u.BqTable); err != nil {
		return err
	}
	return exportBQRows(ctx, u.BqTable.Inserter(), mapping)
}

// ensureTable checks the BigQuery table and updates it if the schema has changed.
func ensureTable(ctx context.Context, table *bigquery.Table) error {
	// Check the table's metadata.
	// It errors out if the table doesn't exist, or the user doesn't have permission
	// to view the table.
	_, err := table.Metadata(ctx)
	if err != nil {
		return err
	}
	// generate table schema using the current proto.
	schema, err := generateSchema()
	if err != nil {
		return err
	}
	return bq.EnsureBQTableFields(ctx, table, schema)
}

func generateSchema() (schema bigquery.Schema, err error) {
	fd, _ := descriptor.MessageDescriptorProto(&dirmdpb.DirBQRow{})
	fdmr, _ := descriptor.MessageDescriptorProto(&dirmdpb.Monorail{})
	fdwpt, _ := descriptor.MessageDescriptorProto(&dirmdpb.WPT{})
	fdbug, _ := descriptor.MessageDescriptorProto(&dirmdpb.Buganizer{})
	fdcros, _ := descriptor.MessageDescriptorProto(&crospb.ChromeOS{})

	fdset := &desc.FileDescriptorSet{File: []*desc.FileDescriptorProto{fd, fdmr, fdwpt, fdbug, fdcros}}
	conv := bq.SchemaConverter{
		Desc:           fdset,
		SourceCodeInfo: make(map[*desc.FileDescriptorProto]bq.SourceCodeInfoMap, len(fdset.File)),
	}
	for _, f := range fdset.File {
		conv.SourceCodeInfo[f], err = descutil.IndexSourceCodeInfo(f)
		if err != nil {
			return nil, errors.Annotate(err, "failed to index source code info in file %q", f.GetName()).Err()
		}
	}
	schema, _, err = conv.Schema("chrome.dir_metadata.DirBQRow")
	return schema, err
}

func exportBQRows(ctx context.Context, ins inserter, mapping *dirmd.Mapping) error {
	batchC := make(chan []*bq.Row)
	// Batch exports rows to BigQuery.
	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		// prepare rows
		defer close(batchC)
		return generateRows(ctx, mapping, batchC)
	})

	eg.Go(func() error {
		// export rows
		return export(ctx, ins, batchC)
	})
	return eg.Wait()
}

func generateRows(ctx context.Context, mapping *dirmd.Mapping, batchC chan []*bq.Row) error {
	partitionTime := timestamppb.New(clock.Now(ctx))
	rows := make([]*bq.Row, 0, maxBatchRowCount)
	for dir, md := range mapping.Dirs {
		row := &dirmdpb.DirBQRow{
			Dir:             dir,
			Monorail:        md.Monorail,
			TeamEmail:       md.TeamEmail,
			Os:              md.Os,
			Wpt:             md.Wpt,
			Buganizer:       md.Buganizer,
			BuganizerPublic: md.BuganizerPublic,
			Chromeos:        md.Chromeos,
			PartitionTime:   partitionTime,
		}
		rows = append(rows, &bq.Row{Message: row})
		if len(rows) >= maxBatchRowCount {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case batchC <- rows:
			}
			rows = make([]*bq.Row, 0, maxBatchRowCount)
		}
	}
	if len(rows) > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case batchC <- rows:
		}
	}
	return nil
}

func hasReason(apiErr *googleapi.Error, reason string) bool {
	for _, e := range apiErr.Errors {
		if e.Reason == reason {
			return true
		}
	}
	return false
}

// inserter is implemented by bigquery.Inserter.
type inserter interface {
	// Put uploads one or more rows to the BigQuery service.
	Put(ctx context.Context, src interface{}) error
}

func export(ctx context.Context, ins inserter, batchC chan []*bq.Row) error {
	eg, ctx := errgroup.WithContext(ctx)
	defer eg.Wait()

	for rows := range batchC {
		rows := rows

		eg.Go(func() error {
			err := retry.Retry(ctx, transient.Only(retry.Default), func() error {
				err := ins.Put(ctx, rows)
				switch e := err.(type) {
				case *googleapi.Error:
					if e.Code == http.StatusForbidden && hasReason(e, "quotaExceeded") {
						err = transient.Tag.Apply(err)
					}
				}
				return err
			}, retry.LogCallback(ctx, "bigquery_put"))

			return err
		})
	}

	return eg.Wait()
}
