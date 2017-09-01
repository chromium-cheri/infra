// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"cloud.google.com/go/bigquery"
	. "github.com/smartystreets/goconvey/convey"
	"golang.org/x/net/context"
)

type mockUploader chan []fakeEvent

func (u mockUploader) Put(ctx context.Context, src interface{}) error {
	srcs := src.([]interface{})
	var fes []fakeEvent
	for _, fe := range srcs {
		fes = append(fes, fe.(fakeEvent))
	}
	u <- fes
	return nil
}

type fakeEvent struct{}

func expectPutCalled(t *testing.T, u mockUploader, want []fakeEvent) {
	select {
	case got := <-u:
		Convey(fmt.Sprintf("Expect Put was called with %v", want), t, func() {
			So(got, ShouldResemble, want)
		})
	case <-time.After(50 * time.Millisecond):
		t.Errorf("timed out waiting for upload")
	}
}

func TestClose(t *testing.T) {
	t.Parallel()

	u := make(mockUploader, 1)
	bu, err := NewBatchUploader(u)
	if err != nil {
		t.Fatal(err)
	}

	closed := false
	defer func() {
		if !closed {
			bu.Close(context.Background())
		}
	}()

	bu.TickC = make(chan time.Time)

	bu.Stage(context.Background(), fakeEvent{})
	Convey("Expect Stage to add event to pending queue", t, func() {
		So(len(bu.pending), ShouldEqual, 1)
	})

	bu.Close(context.Background())
	closed = true

	Convey("Expect Close to flush pending queue", t, func() {
		So(len(bu.pending), ShouldEqual, 0)
	})
	expectPutCalled(t, u, []fakeEvent{{}})
}

func TestUpload(t *testing.T) {
	t.Parallel()

	u := make(mockUploader, 1)
	bu, err := NewBatchUploader(&u)
	if err != nil {
		t.Fatal(err)
	}
	defer bu.Close(context.Background())

	tickc := make(chan time.Time)
	bu.TickC = tickc

	bu.Stage(context.Background(), fakeEvent{})
	Convey("Expect Put to wait for tick to call upload", t, func() {
		So(len(u), ShouldEqual, 0)
	})
	tickc <- time.Time{}
	expectPutCalled(t, u, []fakeEvent{{}})
}

func TestPrepareSrc(t *testing.T) {
	t.Parallel()

	type testCase struct {
		desc    string
		src     interface{}
		wantLen int
	}
	notStruct := 0
	tcs := []testCase{
		{
			desc:    "prepareSrc accepts structs",
			src:     fakeEvent{},
			wantLen: 1,
		},
		{
			desc:    "prepareSrc accepts pointers to structs",
			src:     &fakeEvent{},
			wantLen: 1,
		},
		{
			desc:    "prepareSrc accepts slices of structs",
			src:     []fakeEvent{{}, {}},
			wantLen: 2,
		},
		{
			desc: "prepareSrc accepts slices of pointers to structs",
			src: []*fakeEvent{
				{},
				{},
			},
			wantLen: 2,
		},
		{
			desc:    "prepareSrc does not accept pointers to non-struct types",
			src:     &notStruct,
			wantLen: 0,
		},
		{
			desc:    "prepareSrc does not accept slices of non-struct or non-pointer types",
			src:     []string{"not a struct or pointer"},
			wantLen: 0,
		},
		{
			desc:    "prepareSrc does not accept slices of non-struct or non-pointer types",
			src:     []*int{&notStruct},
			wantLen: 0,
		},
	}
	for _, tc := range tcs {
		s, err := bigquery.InferSchema(fakeEvent{})
		if err != nil {
			t.Fatal(err)
		}
		Convey(tc.desc, t, func() {
			sss, _ := prepareSrc(s, tc.src)
			So(len(sss), ShouldEqual, tc.wantLen)
		})
	}
}

func TestStage(t *testing.T) {
	t.Parallel()

	type testCase struct {
		src     interface{}
		wantLen int
	}
	tcs := []testCase{
		{
			src:     fakeEvent{},
			wantLen: 1,
		},
		{
			src:     []fakeEvent{{}, {}},
			wantLen: 2,
		},
	}
	Convey("Stage can accept single events and slices of events", t, func() {
		for _, tc := range tcs {
			u := make(mockUploader, 1)
			bu, err := NewBatchUploader(&u)
			if err != nil {
				t.Fatal(err)
			}
			defer bu.Close(context.Background())

			bu.Stage(context.Background(), tc.src)
			So(len(bu.pending), ShouldEqual, tc.wantLen)
			So(reflect.ValueOf(bu.pending[0]).Kind(), ShouldEqual, reflect.Struct)
		}
	})
}
