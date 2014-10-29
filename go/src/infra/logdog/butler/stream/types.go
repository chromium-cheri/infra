// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stream

import (
	"time"

	"infra/logdog/types"
)

// 'Tee' options for Streams
type TeeType uint

const (
	// Don't perform any 'tee' on the stream.
	TeeNone = TeeType(0)
	// Forward the stream's data directly through the local STDOUT.
	TeeStdout = TeeType(iota)
	// Forward the stream's data directly through the local STDERR.
	TeeStderr = TeeType(iota)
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
