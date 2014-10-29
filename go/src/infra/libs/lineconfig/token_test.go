// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lineconfig

import (
	. "github.com/smartystreets/goconvey/convey"
	"testing"
)

func Test_EmptyToken(t *testing.T) {
	Convey("With an empty token", t, func() {
		tok := Token("")

		Convey("When split", func() {
			name, value := tok.Split()

			Convey("The 'name' field should be zero-valued", func() {
				So(name, ShouldEqual, "")
			})

			Convey("The 'value' field should be zero-valued", func() {
				So(value, ShouldEqual, "")
			})
		})
	})
}

func Test_NameOnlyToken(t *testing.T) {
	Convey("With a token whose value is 'name'", t, func() {
		tok := Token("name")

		Convey("When split", func() {
			name, value := tok.Split()

			Convey("The 'name' field should be 'name'", func() {
				So(name, ShouldEqual, "name")
			})

			Convey("The 'value' field should be zero-valued", func() {
				So(value, ShouldEqual, "")
			})
		})
	})
}

func TestNameValueToken(t *testing.T) {
	Convey("With a token whose value is 'name=value'", t, func() {
		tok := Token("name=value")

		Convey("When split", func() {
			name, value := tok.Split()

			Convey("The 'name' field should be 'name'", func() {
				So(name, ShouldEqual, "name")
			})

			Convey("The 'value' field should be 'value'", func() {
				So(value, ShouldEqual, "value")
			})
		})
	})
}

func TestNameValueTokenWithMultipleEquals(t *testing.T) {
	Convey("With a token whose value is 'name=value=1=2=3'", t, func() {
		tok := Token("name=value=1=2=3")

		Convey("When split", func() {
			name, value := tok.Split()

			Convey("The 'name' field should be 'name'", func() {
				So(name, ShouldEqual, "name")
			})

			Convey("The 'value' field should 'value=1=2=3'", func() {
				So(value, ShouldEqual, "value=1=2=3")
			})
		})
	})
}
