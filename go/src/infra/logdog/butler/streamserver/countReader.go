// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"io"
)

// Implementation of io.Reader that counts the number of bytes that are read.
type countReader struct {
	R     io.Reader // The underlying io.Reader.
	Count uint64
}

// Implements io.Reader
func (c *countReader) Read(buf []byte) (amount int, err error) {
	amount, err = c.R.Read(buf)
	c.Count += uint64(amount)
	return
}
