// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package time

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGoTimer(t *testing.T) {
	Convey(`A GoTimer instance`, t, func() {
		t := new(GoTimer)

		Convey(`Should start with a nil channel.`, func() {
			So(t.GetC(), ShouldBeNil)
		})

		Convey(`When stopped, should return inactive.`, func() {
			So(t.Stop(), ShouldBeFalse)
		})

		Convey(`When reset`, func() {
			active := t.Reset(1 * time.Hour)
			So(active, ShouldBeFalse)

			Convey(`When reset to a short duration`, func() {
				active := t.Reset(1 * time.Microsecond)

				Convey(`Should return active.`, func() {
					So(active, ShouldBeTrue)
				})

				Convey(`Should trigger shortly.`, func() {
					tm := <-t.GetC()
					So(tm, ShouldNotResemble, time.Time{})
				})
			})

			Convey(`When stopped, should return active and have a non-nil C.`, func() {
				active := t.Stop()
				So(active, ShouldBeTrue)
				So(t.GetC(), ShouldNotBeNil)
			})

			Convey(`When stopped, should return active.`, func() {
				active := t.Stop()
				So(active, ShouldBeTrue)
			})

			Convey(`Should have a non-nil channel.`, func() {
				So(t.GetC(), ShouldNotBeNil)
			})

			Reset(func() {
				t.Stop()
			})
		})
	})
}

func TestTestTimer(t *testing.T) {
	Convey(`A TestTimer instance`, t, func() {
		t := NewTestTimer()

		Convey(`Should have a non-nil C.`, func() {
			So(t.GetC(), ShouldNotBeNil)
		})

		Convey(`When set to Active`, func() {
			t.A = true

			Convey(`When reset, should return active.`, func() {
				active := t.Reset(1 * time.Hour)
				So(active, ShouldBeTrue)
			})

			Convey(`When stopped, should return active.`, func() {
				So(t.Stop(), ShouldBeTrue)

				Convey(`And when stopped again, should return inactive.`, func() {
					So(t.Stop(), ShouldBeFalse)
				})
			})
		})

		Convey(`Should successfully signal.`, func() {
			t.Signal(time.Time{})

			var signalled bool
			select {
			case <-t.GetC():
				signalled = true
			default:
				break
			}
			So(signalled, ShouldBeTrue)
		})
	})
}
