// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package processor

import (
	. "github.com/smartystreets/goconvey/convey"
	"testing"
)

func TestMessage(t *testing.T) {
	Convey(`An empty message.`, t, func() {
		msg := new(Message)

		Convey(`Should have a byte estimate of 0.`, func() {
			So(msg.EstimateBytes(), ShouldEqual, 0)
		})
	})

	Convey(`A message with lines: ["a", "aa"] and data {0x13, 0x37}`, t, func() {
		msg := &Message{
			Lines: []string{"a", "aa"},
			Data:  []byte{0x13, 0x37},
		}

		Convey(`Should have a byte estimate of 5.`, func() {
			So(msg.EstimateBytes(), ShouldEqual, 5)
		})
	})
}
