// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"fmt"
	"testing"
	"time"

	"infra/libs/bqschema/tabledef"

	"cloud.google.com/go/bigquery"

	"golang.org/x/net/context"

	. "github.com/smartystreets/goconvey/convey"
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

func shouldHavePut(actual interface{}, expected ...interface{}) string {
	u := actual.(mockUploader)
	want := make([]*fakeEvent, len(expected))
	for i, exp := range expected {
		want[i] = exp.(*fakeEvent)
	}

	select {
	case got := <-u:
		return ShouldResemble(got, want)
	case <-time.After(50 * time.Millisecond):
		return "timed out waiting for upload"
	}
}

func TestClose(t *testing.T) {
	t.Parallel()

	Convey(`Testing Close`, t, func() {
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
		So(bu.pending, ShouldHaveLength, 1)

		bu.Close()
		closed = true

		So(bu.pending, ShouldHaveLength, 0)
		So(u, shouldHavePut, &fakeEvent{})
	})
}

func TestUpload(t *testing.T) {
	t.Parallel()

	Convey(`Testing Upload`, t, func() {
		u := make(mockUploader, 1)
		bu := NewBatchUploader(&Uploader{
			testPut: u.Put,
		})
		defer bu.Close()

		tickc := make(chan time.Time)
		bu.TickC = tickc

		bu.Stage(&fakeEvent{})
		So(u, ShouldHaveLength, 0)

		tickc <- time.Time{}
		So(u, shouldHavePut, &fakeEvent{})
	})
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

	Convey(`Testing Stage`, t, func() {
		u := make(mockUploader, 1)
		bu := NewBatchUploader(&Uploader{
			testPut: u.Put,
		})
		defer bu.Close()

		for tcIdx, tc := range tcs {
			Convey(fmt.Sprintf(`Test case #%d`, tcIdx), func() {

				bu.Stage(tc.src...)
				So(bu.pending, ShouldHaveLength, tc.wantLen)

				So(bu.pending[0], ShouldHaveSameTypeAs, &fakeEvent{})
			})
		}
	})
}
