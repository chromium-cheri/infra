// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package blobstore

import (
	"io"
)

// LimitedReadCloser is an io.ReadCloser that limits the number of bytes that can be read.
type LimitedReadCloser struct {
	reader io.Reader
	closer io.Closer
}

// Read reads up to len(p) bytes into p.
func (l *LimitedReadCloser) Read(p []byte) (int, error) {
	return l.reader.Read(p)
}

// Close closes the underlying reader.
func (l *LimitedReadCloser) Close() error {
	return l.closer.Close()
}

// LimitReadCloser wraps an io.LimitedReader in a LimitedReadCloser.
func LimitReadCloser(r io.ReadCloser, limit int64) io.ReadCloser {
	return &LimitedReadCloser{
		reader: io.LimitReader(r, limit),
		closer: r,
	}
}
