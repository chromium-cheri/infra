// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stream

import (
	"math"
	"os"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

// Test the TeeType struct.
func TestTeeType(t *testing.T) {
	Convey(`A TeeNone type should return a nil writer`, t, func() {
		So(TeeNone.GetWriter(), ShouldBeNil)
	})

	Convey(`A TeeStdout type should return STDOUT file.`, t, func() {
		So(TeeStdout.GetWriter(), ShouldEqual, os.Stdout)
	})

	Convey(`A TeeStderr type should return STDERR file.`, t, func() {
		So(TeeStderr.GetWriter(), ShouldEqual, os.Stderr)
	})

	Convey(`An invalid value should panic.`, t, func() {
		So(func() { TeeType(math.MaxUint32).GetWriter() }, ShouldPanic)
	})
}
