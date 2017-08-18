// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"fmt"
	"reflect"

	"infra/libs/bqschema/tabledef"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/tsmon/metric"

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

	// DatasetID is the dataset ID that this Uploader is bound to.
	//
	// This is provided for reference; modifying DatasetID will not change the
	// table that Uploader is operating on.
	DatasetID string
	// TableID is the table ID that this Uploader is bound to.
	//
	// This is provided for reference; modifying TableID will not change the table
	// that Uploader is operating on.
	TableID string

	// CounterMetric, if not nil, is a counter metric that will be updated each
	// time a new row is uploaded.
	//
	// CounterMetric should be generated using NewCounterMetric. If a metric is
	// added that doesn't match that metric's signature, Uploader will panic on
	// Put.
	//
	// Note that generating multiple metrics with the same name is illegal, and
	// will cause a panic. If a single metric needs to be reused between Uploader
	// instances, it should be generated once and retained.
	CounterMetric metric.Counter

	// IDGenerator is a function to call to generate a unique Insert ID. If nil,
	// the global insert ID generator will be used.
	IDGenerator func(context.Context) string

	// testPut is used for testing. If it's not nil, the Uploader will call this
	// function instead of its underlying Uploader's Put method.
	//
	// "ss" will be a slice of bigquery.StructSaver instances.
	testPut func(ctx context.Context, ss interface{}) error
}

// NewUploader generates a new Uploader instance using the specified BigQuery
// client and bound to the provided TableDef.
func NewUploader(client *bigquery.Client, t *tabledef.TableDef) *Uploader {
	return &Uploader{
		Uploader:  client.Dataset(t.DatasetId).Table(t.TableId).Uploader(),
		DatasetID: t.DatasetId,
		TableID:   t.TableId,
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

	// Determine our uploading put function. We allow this to be overridden so
	// we can mock Put during testing.
	uploaderPut := u.testPut
	if uploaderPut == nil {
		// (Default) Use our Uploader.
		uploaderPut = u.Uploader.Put
	}

	// Count our successes and failures.
	failures := int64(0)
	err := uploaderPut(ctx, ss)
	if err != nil {
		if pme, ok := err.(bigquery.PutMultiError); ok {
			failures = int64(len(pme))
		} else {
			failures = int64(len(ss))
		}
	}
	successes := int64(len(ss)) - failures

	logging.Fields{
		"tableID":   u.TableID,
		"successes": successes,
		"failures":  failures,
	}.Debugf(ctx, "Uploader.Put finished.")

	// Update our counter metric, if applicable.
	if u.CounterMetric != nil {
		if err := validateUploaderCounterMetric(u.CounterMetric); err != nil {
			panic(err)
		}

		updateCounter := func(count int64, status string) {
			if count <= 0 {
				return
			}

			// Update the counter metric. If this fails, log a warning.
			if err := u.CounterMetric.Add(ctx, count, status); err != nil {
				logging.Fields{
					logging.ErrorKey: err,
					"tableID":        u.TableID,
					"status":         status,
				}.Warningf(ctx, "Failed to update counter metric.")
			}
		}
		updateCounter(successes, "success")
		updateCounter(failures, "failure")
	}

	return err
}
