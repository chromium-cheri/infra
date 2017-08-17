// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"reflect"
	"testing"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/tsmon"
	"go.chromium.org/luci/common/tsmon/store"
	"go.chromium.org/luci/common/tsmon/target"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/option"

	"golang.org/x/net/context"
	"golang.org/x/oauth2"
)

type testSchema struct {
	Foo string
	Bar string
	Baz int64
}

func TestUploader(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	client, err := bigquery.NewClient(ctx, "fake-project", option.WithTokenSource(fakeTokenSource{}))
	if err != nil {
		t.Fatalf("failed to create new BigQuery client: %s", err)
	}

	tsmon.SetStore(ctx, store.NewInMemory(&target.Task{}))
	counter := NewCounterMetric(ctx, "/test/count")

	up := NewUploader(client, testTable)
	up.IDGenerator = func(context.Context) string { return "id" }
	up.CounterMetric = counter

	var lastPut interface{}
	up.testPut = func(ctx context.Context, v interface{}) error {
		lastPut = v
		return nil
	}

	v := &testSchema{"foo", "bar", 1337}
	schema, err := bigquery.InferSchema(v)
	if err != nil {
		t.Errorf("could not infer schema for %T", v)
	}

	if err := up.Put(ctx, v); err != nil {
		t.Errorf("failed to Put struct: %s", err)
	}

	ss := (lastPut).([]*bigquery.StructSaver)
	if len(ss) != 1 {
		t.Errorf("put value has length %d, not 1", len(ss))
	}
	if ss[0].InsertID != "id" {
		t.Errorf("put value has invalid ID %q", ss[0].InsertID)
	}
	if !reflect.DeepEqual(ss[0].Schema, schema) {
		t.Errorf("put value has invalid schema %v", ss[0].Schema)
	}
	if ss[0].Struct != v {
		t.Errorf("put value has invalid struct %v", ss[0].Struct)
	}
}

type fakeTokenSource struct{}

func (ts fakeTokenSource) Token() (*oauth2.Token, error) {
	return nil, errors.New("not implemented")
}
