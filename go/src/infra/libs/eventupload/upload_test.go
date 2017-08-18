// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.chromium.org/luci/common/tsmon"

	"cloud.google.com/go/bigquery"
	bqAPI "google.golang.org/api/bigquery/v2"
	"google.golang.org/api/option"

	"golang.org/x/net/context"

	. "github.com/smartystreets/goconvey/convey"
)

type testSchema struct {
	Foo string
	Bar string
	Baz float64
}

func TestUploader(t *testing.T) {
	t.Parallel()

	Convey(`Testing Uploader`, t, func() {
		ctx := context.Background()

		var bq testBigQueryService
		ts := httptest.NewServer(&bq)
		defer ts.Close()

		// Create a client that connects to our test server.
		client, err := bigquery.NewClient(ctx, "fake-project",
			option.WithEndpoint(ts.URL),
			option.WithHTTPClient(http.DefaultClient))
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

		Convey(`Can add a single item`, func() {
			v := &testSchema{"foo", "bar", 1337}

			So(up.Put(ctx, v), ShouldBeNil)
			So(bq.lastPutRows, ShouldHaveLength, 1)

			ent := bq.lastPutRows[0]
			So(ent.InsertId, ShouldEqual, "id")
			So(ent.Json, ShouldResemble, map[string]bqAPI.JsonValue{"Bar": v.Bar, "Baz": v.Baz, "Foo": v.Foo})

			s, f := counterValues()
			So(s, ShouldEqual, 1)
			So(f, ShouldEqual, 0)
		})

		Convey(`Can add multiple items and count failures`, func() {
			v := &testSchema{"foo", "bar", 1337}

			// Put three entries, return one failure.
			bq.insertFailures = 1
			So(up.Put(ctx, v, v, v), ShouldHaveSameTypeAs, bigquery.PutMultiError{})
			So(bq.lastPutRows, ShouldHaveLength, 3)

			s, f := counterValues()
			So(s, ShouldEqual, 2)
			So(f, ShouldEqual, 1)
		})

		Convey(`Can handle non-PutMultiError errors`, func() {
			v := &testSchema{"foo", "bar", 1337}

			// Put three entries, return one failure.
			bq.generalFailure = true
			So(up.Put(ctx, v, v, v), ShouldNotBeNil)

			s, f := counterValues()
			So(s, ShouldEqual, 0)
			So(f, ShouldEqual, 3)
		})
	})
}

type testBigQueryService struct {
	lastPutRows []*bqAPI.TableDataInsertAllRequestRows
	allPutRows  []*bqAPI.TableDataInsertAllRequestRows

	callC chan struct{}

	insertFailures int
	generalFailure bool
}

func (s *testBigQueryService) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	var b []byte
	if req.Body != nil {
		defer req.Body.Close()

		var err error
		if b, err = ioutil.ReadAll(req.Body); err != nil {
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
	}

	if s.generalFailure {
		rw.WriteHeader(http.StatusInternalServerError)
		return
	}

	var apiReq bqAPI.TableDataInsertAllRequest
	if err := json.NewDecoder(bytes.NewReader(b)).Decode(&apiReq); err != nil {
		rw.WriteHeader(http.StatusInternalServerError)
		return
	}
	s.lastPutRows = apiReq.Rows
	s.allPutRows = append(s.allPutRows, apiReq.Rows...)

	var apiResp bqAPI.TableDataInsertAllResponse
	if s.insertFailures > 0 {
		apiResp.InsertErrors = make([]*bqAPI.TableDataInsertAllResponseInsertErrors, s.insertFailures)
		for i := range apiResp.InsertErrors {
			apiResp.InsertErrors[i] = &bqAPI.TableDataInsertAllResponseInsertErrors{
				Index: int64(i),
				Errors: []*bqAPI.ErrorProto{
					{Message: "FAKE ERROR", Reason: "Test simulated error."},
				},
			}
		}
	}

	if err := json.NewEncoder(rw).Encode(&apiResp); err != nil {
		rw.WriteHeader(http.StatusInternalServerError)
		return
	}

	// If someone specified a channel edge.
	if s.callC != nil {
		s.callC <- struct{}{}
	}
}
