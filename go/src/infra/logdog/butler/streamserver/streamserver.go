// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"errors"

	"infra/logdog/butler/stream"
)

// High-level stream server interface
type StreamServer interface {
	// Performs initial connection and setup, entering a listening state.
	Listen() error
	// Blocks, returning a new Stream when one is available. If the stream server has closed,
	// this will return nil.
	GetStream() stream.Stream
	// Closes the stream server, cleaning up resources.
	Close()
}

var (
	// Error that occurs when a stream configuration is malformed or invalid
	StreamConfigError = errors.New("Failed to read stream configuration")

	// Error that occurs when a stream configuration is malformed or invalid
	MalformedConfigError = errors.New("Malformed or invalid stream configuration")
)

// An client ID, used for logging only
type clientId uint
