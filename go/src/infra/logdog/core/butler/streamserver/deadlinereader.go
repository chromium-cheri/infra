// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"net"
	"time"

	"infra/logdog/core/butler/stream"
)

func newDeadlineReader(conn net.Conn) *deadlineReader {
	return &deadlineReader{
		conn:     conn,
		deadline: DefaultReadTimeout,
	}
}

// Implements io.Reader.Read
func (r *deadlineReader) Read(b []byte) (int, error) {
	// If we have a deadline, apply it before the 'Read()'
	if r.deadline > 0 {
		deadline := time.Now().Add(r.deadline)
		if err := r.conn.SetDeadline(deadline); err != nil {
			return 0, err
		}
	}

	amount, err := r.conn.Read(b)
	if err != nil {
		if neterr, ok := err.(net.Error); ok && neterr.Timeout() {
			err = stream.ReadTimeoutError
		}
	}

	return amount, err
}

// Implements io.Closer.Close
func (r *deadlineReader) Close() error {
	return r.conn.Close()
}
