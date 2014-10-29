// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

// A testing implementation of a Reader that will return whatever data/error it is
// configured with.
type testReader struct{}

// Implements io.Reader.
func (r *testReader) Read(buf []byte) (int, error) {
	for i := range buf {
		buf[i] = 0xAA
	}
	return len(buf), nil
}

func TestCountReader(t *testing.T) {
	Convey(`Given a CountReader backed by a testReader.`, t, func() {
		cr := countReader{R: new(testReader)}

		Convey(`When reading 10 bytes data`, func() {
			amount, err := cr.Read(make([]byte, 10))
			So(err, ShouldBeNil)
			So(amount, ShouldEqual, 10)

			Convey(`Should increment its count by 10.`, func() {
				So(cr.Count, ShouldEqual, 10)
			})
		})
	})
}
