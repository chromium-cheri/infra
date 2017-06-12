// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"context"
	"testing"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/luci/luci-go/common/tsmon/metric"
	"github.com/luci/luci-go/common/tsmon/types"
)

type eventUploader interface {
	Put(ctx context.Context, src interface{}) error
}

type mockUploader struct {
	uploaded []interface{}
}

func (u *mockUploader) Put(ctx context.Context, src interface{}) error {
	u.uploaded = append(u.uploaded, src)
	return nil
}

type fakeEvent struct{}

func TestClose(t *testing.T) {
	ctx := context.Background()
	neverTicker := time.NewTicker(time.Duration(1<<63 - 1)) // Max duration
	fakeMetric := metric.NewCounter("fakeMetricA", "", &types.MetricMetadata{})
	fakeMetricFields := map[string]interface{}{}
	bu := NewBatchUploader(ctx, &mockUploader{}, neverTicker.C, fakeMetric, fakeMetricFields)
	bu.Stage(fakeEvent{})
	if got := len(bu.pending); got != 1 {
		t.Errorf("got: %d; want: 1", got)
	}
	bu.Close()
	if got := len(bu.pending); got != 0 {
		t.Errorf("got: %d; want: 0", got)
	}
	if got := len(bu.u.(*mockUploader).uploaded); got != 1 {
		t.Errorf("got: %d; want: 1", got)
	}
}

func TestUpload(t *testing.T) {
	ctx := context.Background()
	tickc := make(chan time.Time)
	fakeMetric := metric.NewCounter("fakeMetricB", "", &types.MetricMetadata{})
	fakeMetricFields := map[string]interface{}{}
	bu := NewBatchUploader(ctx, &mockUploader{}, tickc, fakeMetric, fakeMetricFields)
	bu.Stage(fakeEvent{})
	if got := len(bu.u.(*mockUploader).uploaded); got != 0 {
		t.Errorf("got: %d; want: 0", got)
	}
	tickc <- time.Time{}
	if got := len(bu.u.(*mockUploader).uploaded); got != 1 {
		t.Errorf("got: %d; want: 1", got)
	}
}

func TestPrepareSrc(t *testing.T) {
	s, err := bigquery.InferSchema(fakeEvent{})
	if err != nil {
		t.Fatal(err)
	}
	processID := "fakeProcessID"
	t.Run("SingleEvent", func(t *testing.T) {
		sss := prepareSrc(s, fakeEvent{}, processID)
		if got := len(sss); got != 1 {
			t.Errorf("got: %d; want: 1", got)
		}
	})
	t.Run("SliceOfEvents", func(t *testing.T) {
		sss := prepareSrc(s, []fakeEvent{{}, {}}, processID)
		if got := len(sss); got != 2 {
			t.Errorf("got: %d; want: 2", got)
		}
	})
}
