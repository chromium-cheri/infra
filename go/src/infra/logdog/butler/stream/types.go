// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stream

import (
	"time"

	"infra/logdog/types"
)

// A map to store stream tags.
type TagMap map[string]string

// General Stream parameters.
type Params struct {
	Name        types.StreamName  // The stream name. This may be empty.
	ContentType types.ContentType // The stream's content type.
	Tags        TagMap            // The tag map, or nil if there are no tags.
}

// Stream configuration.
type Config struct {
	Params // Stream parameters.

	Timestamp  time.Time // The base timestamp of the stream. If non-zero, all stream messages will use this value.
	Tee        TeeType   // The stream's splitting configuration.
	BufferSize uint      // The amount of data to pull from the stream. If zero, a default will be used.
}

// Stream stats collected during processing.
type Stats struct {
	Chunks   uint64 // Number of data chunks read.
	Bytes    uint64 // Number of bytes read.
	Messages uint64 // Number of messages extracted from the Stream.
}

// An interface for a Stream.
type Stream interface {
	// Starts streaming. This must be called before GetMessageSlice or Close may be called.
	Start() error
	// Fetches the next set of messages from the stream. If the stream is finished, will
	// return nil.
	GetMessageSlice() MessageSlice
	// Closes the stream.
	Close()

	// Returns a copy of the Stream's configuration.
	GetParams() Params
	// Returns a copy of the Stream's stats.
	GetStats() Stats
}
