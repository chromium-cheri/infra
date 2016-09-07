// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cloudtail

import (
	"bufio"
	"io"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/tsmon/field"
	"github.com/luci/luci-go/common/tsmon/metric"
	"github.com/luci/luci-go/common/tsmon/types"
)

var (
	droppedCounter = metric.NewCounter("cloudtail/pipe_drops",
		"Log entries read from a pipe and dropped because the sender couldn't keep up",
		types.MetricMetadata{},
		field.String("log"),
		field.String("resource_type"),
		field.String("resource_id"))
)

// PipeReader reads lines from io.Reader, parses and pushes them to the buffer.
type PipeReader struct {
	// ClientID identifies the log stream for monitoring.
	ClientID ClientID

	// Source is a reader to read logs from.
	Source io.Reader

	// PushBuffer knows how to forward log entries to the client.
	PushBuffer PushBuffer

	// Parser converts text lines into log entries, default is StdParser().
	Parser LogParser

	// LineBufferSize defines how many log lines to accumulate (if the flush is
	// blocked) before starting to drop them.
	//
	// Default is 0, which means to never drop lines (stop reading from the
	// source instead).
	LineBufferSize int
}

// Run reads from the reader until EOF or until the context is closed.
//
// Returns error only if reading from io.Reader fails. On EOF or on context
// cancellation returns nil.
func (r *PipeReader) Run(ctx context.Context) error {
	source := make(chan string, r.LineBufferSize)
	result := make(chan error, 1)

	go func() {
		defer close(source)

		scanner := bufio.NewScanner(r.Source)
		defer func() {
			result <- scanner.Err()
			close(result)
		}()

		for scanner.Scan() {
			if r.LineBufferSize == 0 {
				select {
				case <-ctx.Done():
					return
				case source <- scanner.Text(): // Blocking.
				}
			} else {
				select {
				case <-ctx.Done():
					return
				case source <- scanner.Text():
				default:
					// The buffer is full - drop this log line rather than blocking the pipe.
					droppedCounter.Add(ctx, 1, r.ClientID.LogID, r.ClientID.ResourceType, r.ClientID.ResourceID)
				}
			}
		}
	}()

	drainChannel(ctx, source, r.Parser, r.PushBuffer)
	return <-result
}
