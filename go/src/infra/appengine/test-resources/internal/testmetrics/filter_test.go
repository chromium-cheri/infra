// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testmetrics

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestConvertFilterString(t *testing.T) {
	t.Parallel()

	Convey("parameters", t, func() {
		parameters := map[string]interface{}{}
		Convey("dont add empty filter", func() {
			err := AddFilterStringParameters("", parameters)
			So(parameters, ShouldBeEmpty)
			So(err, ShouldBeNil)
		})
		Convey("add single equivalent", func() {
			err := AddFilterStringParameters("name=some_test_name", parameters)
			So(err, ShouldBeNil)
			So(parameters, ShouldContainKey, "name")
			So(parameters["name"], ShouldEqual, "some_test_name")
		})
		Convey("add multiple terms", func() {
			err := AddFilterStringParameters("name=some_test_name&&builder=some_builder", parameters)
			So(err, ShouldBeNil)
			So(parameters, ShouldContainKey, "name")
			So(parameters["name"], ShouldEqual, "some_test_name")
			So(parameters, ShouldContainKey, "builder")
			So(parameters["builder"], ShouldEqual, "some_builder")
		})
		Convey("ignores whitespace", func() {
			err := AddFilterStringParameters("  test_id=   some_test_name", parameters)
			So(err, ShouldBeNil)
			So(parameters, ShouldContainKey, "test_id")
			So(parameters["test_id"], ShouldEqual, "some_test_name")
		})
		Convey("add regex", func() {
			err := AddFilterStringParameters("test_id~some_test_name", parameters)
			So(err, ShouldBeNil)
			So(parameters, ShouldContainKey, "test_id_regex")
			So(parameters["test_id_regex"], ShouldEqual, "some_test_name")
		})
		Convey("add mixed equivalent regex", func() {
			err := AddFilterStringParameters("name~some_test_name&&builder=some_builder", parameters)
			So(err, ShouldBeNil)
			So(parameters, ShouldContainKey, "name_regex")
			So(parameters["name_regex"], ShouldEqual, "some_test_name")
			So(parameters, ShouldContainKey, "builder")
			So(parameters["builder"], ShouldEqual, "some_builder")
		})
		Convey("dont add with no comparison", func() {
			err := AddFilterStringParameters("bad_columnthrow_away", parameters)
			So(parameters, ShouldBeEmpty)
			So(err, ShouldNotBeNil)
		})
	})
}
