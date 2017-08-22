// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bqevent

import (
	"fmt"
	"reflect"

	"infra/libs/bqschema/tabledef"

	"go.chromium.org/luci/common/errors"

	"cloud.google.com/go/bigquery"

	"golang.org/x/net/context"
)

// Uploader wraps a bigquery.Uploader, offering a variant of Put that
// automatically sets insert IDs on the underlying struct.
//
// An Uploader can be obtained using NewUploader, or by explicitly constructing
// it.
type Uploader struct {
	// Uploader is the underlying Client-bound BigQuery uploader to use.
	//
	// The Uploader's parameters may be directly modified by the user.
	*bigquery.Uploader

	// IDGenerator is a function to call to generate a unique Insert ID. If nil,
	// the global insert ID generator will be used.
	IDGenerator func(context.Context) string
}

// NewUploader generates a new Uploader instance using the specified BigQuery
// client and bound to the provided TableDef.
func NewUploader(client *bigquery.Client, t *tabledef.TableDef) *Uploader {
	return &Uploader{
		Uploader: client.Dataset(t.Dataset.ID()).Table(t.TableId).Uploader(),
	}
}

// Put uploads a set of structures to the specified table.
//
// Transient errors will be automatically retried. If a deadline is required,
// it must be enforced via Context.
//
// If non-transient row insertion errors are encountered, they will be returned
// as a bigquery.PutMultiError.
func (u *Uploader) Put(ctx context.Context, s ...interface{}) error {
	if len(s) == 0 {
		return nil
	}

	// Get the InsertIDGenerator to use.
	g := u.IDGenerator
	if g == nil {
		g = globalIDGenerator.Generate
	}

	// Create a StructSaver for each struct that is being uploaded.
	//
	// We assume all structs share a schema, so after we derive the first schema,
	// we will enforce that all other structs match.
	var typ reflect.Type
	var schema bigquery.Schema

	ss := make([]*bigquery.StructSaver, len(s))
	for i, v := range s {
		// The first time around, store the type of an element.
		if i == 0 {
			var err error
			if schema, err = bigquery.InferSchema(v); err != nil {
				return errors.Annotate(err, "could not generate schema for entry #%d (%T)", i, v).Err()
			}

			// Record the type so we can assert that other elements match it.
			typ = reflect.TypeOf(v)
		} else {
			if reflect.TypeOf(v) != typ {
				panic(fmt.Errorf("inconsistent event types: %T != %T", s[0], v))
			}
		}

		ss[i] = &bigquery.StructSaver{
			InsertID: g(ctx),
			Schema:   schema,
			Struct:   v,
		}
	}

	return u.Uploader.Put(ctx, ss)
}
