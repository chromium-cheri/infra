// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"testing"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/tsmon"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/option"

	"golang.org/x/net/context"
	"golang.org/x/oauth2"

	. "github.com/smartystreets/goconvey/convey"
)

type testSchema struct {
	Foo string
	Bar string
	Baz int64
}

func TestUploader(t *testing.T) {
	t.Parallel()

	schema, err := bigquery.InferSchema(&testSchema{})
	if err != nil {
		t.Fatalf("could not infer schema")
	}

	Convey(`Testing Uploader`, t, func() {
		ctx := context.Background()

		// Create a bogus client. It won't do anything unless we use it, and we'll
		// be overriding "testPut".
		client, err := bigquery.NewClient(ctx, "fake-project", option.WithTokenSource(fakeTokenSource{}))
		if err != nil {
			t.Fatalf("failed to create new BigQuery client: %s", err)
		}

		// Setup a timeseries store and a method to pull counter metrics from it.
		ctx, _ = tsmon.WithDummyInMemory(ctx)
		counter := NewCounterMetric(ctx, "/test/count")
		counterValues := func() (successes int64, failures int64) {
			must := func(v int64, err error) int64 {
				if err != nil {
					panic(err)
				}
				return v
			}

			successes = must(counter.Get(ctx, "success"))
			failures = must(counter.Get(ctx, "failure"))
			return
		}

		up := NewUploader(client, testTable)
		up.IDGenerator = func(context.Context) string { return "id" }
		up.CounterMetric = counter

		var lastPut []*bigquery.StructSaver
		var putErr error
		up.testPut = func(ctx context.Context, v interface{}) error {
			lastPut = v.([]*bigquery.StructSaver)
			return putErr
		}

		Convey(`Can add a single item`, func() {
			v := &testSchema{"foo", "bar", 1337}

			So(up.Put(ctx, v), ShouldBeNil)
			So(lastPut, ShouldHaveLength, 1)

			ent := lastPut[0]
			So(ent.InsertID, ShouldEqual, "id")
			So(ent.Schema, ShouldResemble, schema)
			So(ent.Struct, ShouldEqual, v)

			s, f := counterValues()
			So(s, ShouldEqual, 1)
			So(f, ShouldEqual, 0)
		})

		Convey(`Can add multiple items and count failures`, func() {
			v := &testSchema{"foo", "bar", 1337}

			// Put three entries, return one failure.
			putErr = bigquery.PutMultiError{
				bigquery.RowInsertionError{},
			}
			So(up.Put(ctx, v, v, v), ShouldHaveSameTypeAs, bigquery.PutMultiError{})
			So(lastPut, ShouldHaveLength, 3)

			s, f := counterValues()
			So(s, ShouldEqual, 2)
			So(f, ShouldEqual, 1)
		})

		Convey(`Can handle non-PutMultiError errors`, func() {
			v := &testSchema{"foo", "bar", 1337}

			// Put three entries, return one failure.
			putErr = errors.New("some random failure")
			So(up.Put(ctx, v, v, v), ShouldEqual, putErr)

			s, f := counterValues()
			So(s, ShouldEqual, 0)
			So(f, ShouldEqual, 3)
		})
	})
}

type fakeTokenSource struct{}

func (ts fakeTokenSource) Token() (*oauth2.Token, error) {
	return nil, errors.New("not implemented")
}
