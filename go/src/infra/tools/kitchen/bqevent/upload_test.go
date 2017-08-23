// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bqevent

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"infra/libs/bqschema/tabledef"

	"cloud.google.com/go/bigquery"
	bqAPI "google.golang.org/api/bigquery/v2"
	"google.golang.org/api/option"

	"golang.org/x/net/context"

	. "github.com/smartystreets/goconvey/convey"
)

var testTable = &tabledef.TableDef{
	Dataset: tabledef.TableDef_RAW_EVENTS,
	TableId: "table",
}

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

		up := NewUploader(client, testTable)
		up.IDGenerator = func(context.Context) string { return "id" }

		Convey(`Can add a single item`, func() {
			v := &testSchema{"foo", "bar", 1337}

			So(up.Put(ctx, v), ShouldBeNil)
			So(bq.lastPutRows, ShouldHaveLength, 1)

			ent := bq.lastPutRows[0]
			So(ent.InsertId, ShouldEqual, "id")
			So(ent.Json, ShouldResemble, map[string]bqAPI.JsonValue{"Bar": v.Bar, "Baz": v.Baz, "Foo": v.Foo})
		})

		Convey(`Can add multiple items and count failures`, func() {
			v := &testSchema{"foo", "bar", 1337}

			// Put three entries, return one failure.
			bq.insertFailures = 1
			So(up.Put(ctx, v, v, v), ShouldHaveSameTypeAs, bigquery.PutMultiError{})
			So(bq.lastPutRows, ShouldHaveLength, 3)
		})

		Convey(`Can handle non-PutMultiError errors`, func() {
			v := &testSchema{"foo", "bar", 1337}

			// Put three entries, return one failure.
			bq.generalFailure = true
			So(up.Put(ctx, v, v, v), ShouldNotBeNil)
		})
	})
}

type testBigQueryService struct {
	lastPutRows []*bqAPI.TableDataInsertAllRequestRows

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
}
