// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package iotools

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

type testLogHexOutput []string

func (o *testLogHexOutput) Infoln(a ...interface{}) {
	*o = append(*o, fmt.Sprintln(a...))
}

func TestLogHex(t *testing.T) {
	Convey(`Given logging configured to write to a test logger`, t, func() {
		var o testLogHexOutput

		Convey(`Properly logs an empty byte array.`, func() {
			LogHex([]byte{}, &o)
			So(o, ShouldResemble, testLogHexOutput{"\n"})
		})

		Convey(`Properly logs an 32-byte array.`, func() {
			data := make([]byte, 32)
			for i := range data {
				data[i] = byte(i)
			}
			LogHex(data, &o)
			So(o, ShouldResemble, testLogHexOutput{
				"00000000  00 01 02 03 04 05 06 07  08 09 0a 0b 0c 0d 0e 0f  |................|\n",
				"00000010  10 11 12 13 14 15 16 17  18 19 1a 1b 1c 1d 1e 1f  |................|\n",
				"\n",
			})
		})
	})
}
