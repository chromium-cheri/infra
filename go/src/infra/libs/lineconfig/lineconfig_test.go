// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lineconfig

import (
	. "github.com/smartystreets/goconvey/convey"
	"testing"
)

func Test_LineConfig_BasicFunctionality(t *testing.T) {
	Convey("Given a multi-field LineConfig object", t, func() {
		lc := new(LineConfig)
		s := lc.Flags.String("field-str", "", "String field.")
		i := lc.Flags.Int("field-int", 0, "Integer field.")
		d := lc.Flags.String("field-default", "default", "Another string field.")

		Convey("When parsed with a valid field set", func() {
			err := lc.Parse("field-str=foo,field-int=123")
			Convey("It should parse without error.", FailureHalts, func() {
				So(err, ShouldBeNil)
			})

			Convey("It should parse 'field-str' as 'foo'", func() {
				So(*s, ShouldEqual, "foo")
			})

			Convey("It should parse 'field-int' as 123", func() {
				So(*i, ShouldEqual, 123)
			})

			Convey("It should leave 'field-default' to its default value, 'default'", func() {
				So(*d, ShouldEqual, "default")
			})
		})

		Convey("When parsed with an unexpected field", func() {
			err := lc.Parse("field-invalid=foo")

			Convey("It should error.", FailureHalts, func() {
				So(err, ShouldNotBeNil)
			})
		})

		Convey("It should return a valid usage string.", func() {
			So(lc.Usage(), ShouldEqual, "[,field-default=<field-default>][,field-int=<field-int>][,field-str=<field-str>]")
		})
	})
}
