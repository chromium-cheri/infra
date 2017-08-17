// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package eventupload is a library for streaming events to BigQuery.
package eventupload

import (
	"sync"
	"time"

	"go.chromium.org/luci/common/logging"

	"google.golang.org/api/support/bundler"

	"golang.org/x/net/context"
)

const (
	// DefaultBundleDelayThreshold is the default value for Bundler's
	// DelayThreshold.
	DefaultBundleDelayThreshold = time.Minute
)

// BatchUploader contains the necessary data for asynchronously sending batches
// of event row data to BigQuery.
type BatchUploader struct {
	// UploadContext is the Context to use when submitting bundled events.
	//
	// If nil, a default background Context will be used. This is likely not
	// functional in AppEngine environments.
	UploadContext context.Context

	// Uploader is the Uploader instance to use when submitting bundled events.
	// This field is required.
	Uploader *Uploader

	// DelayThreshold is the maximum amount of time bundled data will be retained
	// before being emitted.
	//
	// If <=0, DefaultBundleDelayThreshold will be used.
	DelayThreshold time.Duration
	// CountThreshold is the maximum number of bundled entries to buffer before
	// forcing a flush.
	//
	// If <=0, no maximum will be enforced.
	CountThreshold int

	initOnce sync.Once
	bundler  *bundler.Bundler
}

func (b *BatchUploader) initialize() {
	b.initOnce.Do(func() {
		bb := bundler.NewBundler(batchUploaderEvent{}, b.bundleHandler)
		bb.DelayThreshold = b.DelayThreshold
		bb.BundleCountThreshold = b.CountThreshold

		if bb.DelayThreshold <= 0 {
			bb.DelayThreshold = DefaultBundleDelayThreshold
		}

		b.bundler = bb
	})
}

// Put adds one or more event structure to the batcher. Put returns immediately,
// enqueueing the events for upload at a later time.
func (b *BatchUploader) Put(s ...interface{}) error {
	if len(s) == 0 {
		return nil
	}
	b.initialize()
	for _, v := range s {
		if err := b.bundler.Add(batchUploaderEvent{v}, 0); err != nil {
			return err
		}
	}
	return nil
}

// Flush causes any buffered events to be sent, blocking until the BatchUploader
// is empty.
func (b *BatchUploader) Flush() {
	b.initialize()
	b.bundler.Flush()
}

func (b *BatchUploader) bundleHandler(slice interface{}) {
	eventSlice := slice.([]batchUploaderEvent)
	events := make([]interface{}, len(eventSlice))
	for i, e := range eventSlice {
		events[i] = e.event
	}

	ctx := b.UploadContext
	if ctx == nil {
		ctx = context.Background()
	}
	if err := b.Uploader.Put(ctx, events...); err != nil {
		logging.Fields{
			logging.ErrorKey: err,
			"count":          len(events),
		}.Errorf(ctx, "Failed to upload events.")
	}
}

type batchUploaderEvent struct {
	event interface{}
}
