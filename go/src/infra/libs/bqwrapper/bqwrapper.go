// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package bqwrapper is a wrapper around the bigquery API.
//
// It does some things a little differently. The real bigquery go library uses a fluent interface.
// This library does not.
//
// It does not expose very much (only what is necessary for the projects that are using it).
// If you need more functionality, please send a CL.
//
// Anyway, the wrapper interface has two implementations:
//
// 1) CloudBQ -- the production one.
// 2) MemBQ   -- the testing one, which is implemented on top of the datastore emulator that we already have.
//
// I have made some attempt to mimic the semantics of the real BigQuery, but I didn't try very hard.
// This package is mostly there to allow unit code that uses bigquery to be unit-tested in a reasonable way.
package bqwrapper

import (
	"context"

	"cloud.google.com/go/bigquery"

	"go.chromium.org/luci/gae/service/datastore"
)

// BQIf is the bigquery wrapper interface.
type BQIf interface {
	// Put inserts some records into Bigquery.
	//
	// Note that you always specify the projectID, dataset, and table.
	Put(ctx context.Context, projectID string, dataset string, table string, data []bigquery.ValueSaver) error

	// UniversalRowQuery is a backdoor for testing.
	//
	// In prod, it just gives you nil.
	//
	// In the test version, it gives you back a query that can be used to query all of the
	// rows stored in the emulated datastore emulating BigQuery.
	UniversalRowQuery(ctx context.Context) *datastore.Query
}
