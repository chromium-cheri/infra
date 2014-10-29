// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package processor

import (
	"bytes"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestBinaryProcessor(t *testing.T) {
	Convey(`Given an empty BinaryProcessor instance`, t, func() {
		b := BinaryProcessor{}

		Convey(`When run with no bytes, returns nil.`, func() {
			So(b.Process(true), ShouldBeNil)
		})

		Convey(`When 20 0xAA bytes are appended`, func() {
			b.Append(bytes.Repeat([]byte{0xAA}, 20))

			Convey(`Returns nil when run non-terminally.`, func() {
				So(b.Process(false), ShouldBeNil)
			})

			Convey(`Returns 20*{0xAA} when run terminally.`, func() {
				So(b.Process(true).Data, ShouldResemble, bytes.Repeat([]byte{0xAA}, 20))
			})

			Convey(`Is empty when reset.`, func() {
				b.reset()
				So(b.Process(true), ShouldBeNil)
			})
		})

		Convey(`When incrementing bytes 0x00 - 0xFF are appended, one at a time`, func() {
			data := make([]byte, 0x100)
			for i := 0; i <= 0xFF; i++ {
				data[i] = byte(i)
				b.Append([]byte{byte(i)})
			}

			Convey(`The resulting non-terminal message should be nil.`, func() {
				So(b.Process(false), ShouldBeNil)
			})

			Convey(`The resulting terminal message`, func() {
				msg := b.Process(true)

				Convey(`Should have a nil Text field.`, func() {
					So(msg.Lines, ShouldBeNil)
				})

				Convey(`Should contain the incrementing bytes in its Data field.`, func() {
					So(msg.Data, ShouldResemble, data)
				})

				Convey(`Follow-up messages should return nil.`, func() {
					So(b.Process(false), ShouldBeNil)
					So(b.Process(true), ShouldBeNil)
				})
			})
		})
	})
}
