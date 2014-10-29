// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stream

import (
	"io"
	"os"
)

// 'Tee' options for Streams
type TeeType uint

const (
	// Don't perform any 'tee' on the stream.
	TeeNone = TeeType(iota)
	// Forward the stream's data directly through the local STDOUT.
	TeeStdout
	// Forward the stream's data directly through the local STDERR.
	TeeStderr
)

func (t TeeType) GetWriter() io.Writer {
	switch t {
	case TeeNone:
		return nil

	case TeeStdout:
		return os.Stdout

	case TeeStderr:
		return os.Stderr

	default:
		panic("Unknown tee type.")
	}
}
