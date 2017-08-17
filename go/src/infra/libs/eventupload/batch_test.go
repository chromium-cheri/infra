// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"reflect"
	"testing"
	"time"

	"infra/libs/bqschema/tabledef"

	"cloud.google.com/go/bigquery"

	"golang.org/x/net/context"
)

var testTable = &tabledef.TableDef{
	DatasetId: "dataset",
	TableId:   "table",
}

type mockUploader chan []fakeEvent

func (u mockUploader) Put(ctx context.Context, ss interface{}) error {
	events := ss.([]*bigquery.StructSaver)
	var fes []fakeEvent
	for _, evt := range events {
		fes = append(fes, evt.Struct.(fakeEvent))
	}
	u <- fes
	return nil
}

type fakeEvent struct{}

func expectPutCalled(t *testing.T, u mockUploader, want []fakeEvent) {
	select {
	case got := <-u:
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got: %v; want: %v", got, want)
		}
	case <-time.After(50 * time.Millisecond):
		t.Errorf("timed out waiting for upload")
	}
}

func TestFlush(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	u := make(mockUploader, 1)
	bu := BatchUploader{
		Uploader: &Uploader{
			Table:   testTable,
			testPut: u.Put,
		},
	}

	bu.Put(ctx, fakeEvent{})
	bu.Flush()
	expectPutCalled(t, u, []fakeEvent{{}})
}

func TestUpload(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	u := make(mockUploader, 1)
	bu := BatchUploader{
		DelayThreshold: time.Millisecond,
		Uploader: &Uploader{
			Table:   testTable,
			testPut: u.Put,
		},
	}
	defer bu.Flush()

	bu.Put(ctx, fakeEvent{})
	time.Sleep(time.Millisecond)
	expectPutCalled(t, u, []fakeEvent{{}})
}
