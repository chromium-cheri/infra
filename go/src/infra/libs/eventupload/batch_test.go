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

type mockUploader chan []*fakeEvent

func (u mockUploader) Put(ctx context.Context, ss interface{}) error {
	events := ss.([]*bigquery.StructSaver)
	var fes []*fakeEvent
	for _, evt := range events {
		fes = append(fes, evt.Struct.(*fakeEvent))
	}
	u <- fes
	return nil
}

type fakeEvent struct {
	Foo string
}

func expectPutCalled(t *testing.T, u mockUploader, want []*fakeEvent) {
	select {
	case got := <-u:
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got: %v; want: %v", got, want)
		}
	case <-time.After(50 * time.Millisecond):
		t.Errorf("timed out waiting for upload")
	}
}

func TestClose(t *testing.T) {
	t.Parallel()

	u := make(mockUploader, 1)
	bu := NewBatchUploader(&Uploader{
		testPut: u.Put,
	})

	closed := false
	defer func() {
		if !closed {
			bu.Close()
		}
	}()

	bu.TickC = make(chan time.Time)

	bu.Stage(&fakeEvent{})
	if got, want := len(bu.pending), 1; got != want {
		t.Errorf("got: %d; want: %d", got, want)
	}

	bu.Close()
	closed = true

	if got, want := len(bu.pending), 0; got != want {
		t.Errorf("got: %d; want: %d", got, want)
	}
	expectPutCalled(t, u, []*fakeEvent{&fakeEvent{}})
}

func TestUpload(t *testing.T) {
	t.Parallel()

	u := make(mockUploader, 1)
	bu := NewBatchUploader(&Uploader{
		testPut: u.Put,
	})
	defer bu.Close()

	tickc := make(chan time.Time)
	bu.TickC = tickc

	bu.Stage(&fakeEvent{})
	if got, want := len(u), 0; got != want {
		t.Errorf("got: %d; want: %d", got, want)
	}
	tickc <- time.Time{}
	expectPutCalled(t, u, []*fakeEvent{&fakeEvent{}})
}

func TestStage(t *testing.T) {
	t.Parallel()

	type testCase struct {
		src     []interface{}
		wantLen int
	}
	tcs := []testCase{
		{
			src:     []interface{}{&fakeEvent{}},
			wantLen: 1,
		},
		{
			src:     []interface{}{&fakeEvent{}, &fakeEvent{}},
			wantLen: 2,
		},
	}
	for _, tc := range tcs {
		u := make(mockUploader, 1)
		bu := NewBatchUploader(&Uploader{
			testPut: u.Put,
		})
		defer bu.Close()

		bu.Stage(tc.src...)
		if got, want := len(bu.pending), tc.wantLen; got != want {
			t.Errorf("got: %d; want: %d", got, want)
		}
		got := reflect.ValueOf(bu.pending[0]).Kind()
		want := reflect.Ptr
		if got != want {
			t.Errorf("got: %s; want: %s", got, want)
		}
	}
}
