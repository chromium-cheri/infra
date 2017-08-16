// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"infra/libs/bqschema/tabledef"

	"go.chromium.org/luci/common/errors"

	"cloud.google.com/go/bigquery"

	"golang.org/x/net/context"
)

// UploadConfig manages an upload configuration.
type UploadConfig struct {
	// Client is the BigQuery client to use.
	Client *bigquery.Client

	// G is the ID generator to use. If nil, the global ID generator will be used.
	G *InsertIDGenerator

	// Registry is the schema registry to use. If nil, the global schema registry
	// will be used.
	Registry *SchemaRegistry
}

// Upload uploads a set of structures to the specified table.
//
// Transient errors will be automatically retried. If a deadline is required,
// it must be enforced via Context.
//
// If non-transient row insertion errors are encountered, they will be returned
// as a bigquery.PutMultiError.
func (cfg *UploadConfig) Upload(c context.Context, t *tabledef.TableDef, s ...interface{}) error {
	if len(s) == 0 {
		return nil
	}

	// Get the InsertIDGenerator to use.
	g := cfg.G
	if g == nil {
		g = &id
	}

	// Determine our schema registry.
	reg := cfg.Registry
	if reg == nil {
		reg = &globalSchemaRegistry
	}

	// Create a StructSaver for each struct that is being uploaded.
	ss := make([]*bigquery.StructSaver, len(s))
	for i, v := range s {
		schema, err := reg.SchemaFor(v)
		if err != nil {
			return errors.Annotate(err, "could not generate schema for entry #%d (%T)", i, v).Err()
		}

		ss[i] = &bigquery.StructSaver{
			InsertID: g.Generate(c),
			Schema:   schema,
			Struct:   v,
		}
	}

	up := cfg.Client.Dataset(t.DatasetId).Table(t.TableId).Uploader()
	if err := up.Put(c, ss); err != nil {

	}
	return nil
}

// Upload uploads a set of structures to the specified table.
//
// Transient errors will be automatically retried. If a deadline is required,
// it must be enforced via Context.
//
// If non-transient row insertion errors are encountered, they will be returned
// as a bigquery.PutMultiError.
func Upload(c context.Context, client *bigquery.Client, t *tabledef.TableDef, s ...interface{}) error {
	return (&UploadConfig{
		Client: client,
	}).Upload(c, t, s...)
}
