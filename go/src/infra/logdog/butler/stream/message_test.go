// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stream

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	buttime "infra/libs/time"
	"infra/logdog/butler/processor"
)

var (
	testNow   = time.Unix(1420070400, 0).UTC() // January 1, 2015
	testClock = buttime.FakeClock{T: testNow}
)

func TestMessage(t *testing.T) {
	Convey(`An empty message`, t, func() {
		msg := new(Message)

		Convey(`Should fill its time with the current time.`, func() {
			msg := msg
			msg.FillTime(testClock)
			So(msg.Timestamp, ShouldResemble, testNow)
		})

		Convey(`Should register as empty.`, func() {
			msg := msg
			So(msg.Empty(), ShouldBeTrue)
		})

		Convey(`Should have a timestamp of testNow.`, func() {
			msg := msg
			msg.Timestamp = testNow
			So(msg.GetTimestampU64(), ShouldEqual, testNow.Unix())
		})
	})

	Convey(`A populated message`, t, func() {
		now := time.Unix(1388534400, 0).UTC() // January 1, 2014
		msg := Message{
			Message:   processor.Message{Lines: []string{"Test", "Message"}},
			Timestamp: now,
			Index:     12345,
			Terminal:  false,
		}

		Convey(`Should not fill with the current time.`, func() {
			msg := msg
			msg.FillTime(testClock)
			So(msg.Timestamp, ShouldResemble, now)
		})

		Convey(`Should not register as empty.`, func() {
			So(msg.Empty(), ShouldBeFalse)
		})

		Convey(`Should have the correct string conversion.`, func() {
			msg := msg
			expected := `Message{index=12345,terminal=false,timestamp=2014-01-01 00:00:00 +0000 UTC,lines=2,data=0}`
			So(msg.String(), ShouldEqual, expected)
		})
	})
}
