// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"google.golang.org/api/option"

	"infra/libs/bqschema/tabledef"

	"cloud.google.com/go/bigquery"

	"golang.org/x/net/context"

	. "github.com/smartystreets/goconvey/convey"
)

var testTable = &tabledef.TableDef{
	Dataset: tabledef.TableDef_RAW_EVENTS,
	TableId: "table",
}

type fakeEvent struct {
	Foo string
}

func TestBatch(t *testing.T) {
	t.Parallel()

	stageTestCases := []struct {
		src     []interface{}
		wantLen int
	}{
		{
			src:     []interface{}{&fakeEvent{}},
			wantLen: 1,
		},
		{
			src:     []interface{}{&fakeEvent{}, &fakeEvent{}},
			wantLen: 2,
		},
	}

	Convey(`Testing BatchUploader`, t, func() {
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

		Convey(`Testing Close`, func() {
			bu := NewBatchUploader(NewUploader(client, testTable))

			closed := false
			defer func() {
				if !closed {
					bu.Close()
				}
			}()

			bu.TickC = make(chan time.Time)

			bu.Stage(&fakeEvent{})
			So(bu.pending, ShouldHaveLength, 1)

			bu.Close()
			closed = true

			So(bu.pending, ShouldHaveLength, 0)
			So(bq.allPutRows, ShouldHaveLength, 1)
		})

		Convey(`Testing Upload`, func() {
			bq.callC = make(chan struct{})

			bu := NewBatchUploader(NewUploader(client, testTable))
			defer bu.Close()

			tickc := make(chan time.Time)
			bu.TickC = tickc

			bu.Stage(&fakeEvent{})
			So(bq.allPutRows, ShouldHaveLength, 0)

			tickc <- time.Time{}
			<-bq.callC
			So(bq.allPutRows, ShouldHaveLength, 1)
		})

		Convey(`Testing Stage`, func() {
			bu := NewBatchUploader(NewUploader(client, testTable))
			defer bu.Close()

			for tcIdx, tc := range stageTestCases {
				Convey(fmt.Sprintf(`Test case #%d`, tcIdx), func() {

					bu.Stage(tc.src...)
					So(bu.pending, ShouldHaveLength, tc.wantLen)
				})
			}
		})
	})
}
