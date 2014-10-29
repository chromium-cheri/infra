// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package iotools

import (
	"net"
	"time"

	"infra/logdog/butler/stream"
)

// Wrapper around a net.Conn that applies a stream properties on 'Read()' and 'Close()' boundaries.
type DeadlineReader struct {
	Conn     net.Conn      // The underlying connection
	Deadline time.Duration // The read deadline to apply prior to each 'Read()'
}

// Implements io.Reader.Read
func (r *DeadlineReader) Read(b []byte) (int, error) {
	if r.Conn == nil {
		panic("Connection is nil.")
	}

	// If we have a deadline, apply it before the 'Read()'
	if r.Deadline > 0 {
		deadline := time.Now().Add(r.Deadline)
		if err := r.Conn.SetDeadline(deadline); err != nil {
			return 0, err
		}
	}

	amount, err := r.Conn.Read(b)
	if err != nil {
		if neterr, ok := err.(net.Error); ok && neterr.Timeout() {
			err = stream.ReadTimeoutError
		}
	}

	return amount, err
}

// Implements io.Closer.Close
func (r *DeadlineReader) Close() error {
	if r.Conn == nil {
		panic("Connection is nil.")
	}

	return r.Conn.Close()
}
