// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestPlistReading(t *testing.T) {
	t.Parallel()

	Convey("getXcodeVersion works", t, func() {
		Convey("for valid plist", func() {
			version, err := getXcodeVersion("testdata/version.plist")
			So(err, ShouldBeNil)
			So(version, ShouldEqual, "TESTVERSION")
		})
		Convey("when version is missing", func() {
			_, err := getXcodeVersion("testdata/badKeys.plist")
			So(err, ShouldNotBeNil)
		})
		Convey("when version file is broken", func() {
			_, err := getXcodeVersion("testdata/broken.plist")
			So(err, ShouldNotBeNil)
		})
		Convey("when version file is missing", func() {
			_, err := getXcodeVersion("testdata/nonexistent")
			So(err, ShouldNotBeNil)
		})
	})

	Convey("getXcodeLicenseInfo works", t, func() {
		Convey("for valid plist", func() {
			lid, lt, err := getXcodeLicenseInfo("testdata/licenseInfoGood.plist")
			So(err, ShouldBeNil)
			So(lid, ShouldEqual, "TESTID")
			So(lt, ShouldEqual, "Beta")
		})
		Convey("when license keys are missing", func() {
			_, _, err := getXcodeLicenseInfo("testdata/badKeys.plist")
			So(err, ShouldNotBeNil)
		})
		Convey("when license file is broken", func() {
			_, _, err := getXcodeLicenseInfo("testdata/broken.plist")
			So(err, ShouldNotBeNil)
		})
		Convey("when license file is missing", func() {
			_, _, err := getXcodeLicenseInfo("testdata/nonexistent")
			So(err, ShouldNotBeNil)
		})
	})

	Convey("makePackages works", t, func() {
		Convey("for a valid directory without exclusions", func() {
			packages, err := makePackages("testdata/WalkDir", nil, nil)
			So(err, ShouldBeNil)
			So(packages.macFiles, ShouldResemble, []string{
				"A/B/b",
				"A/B/b2",
				"A/a",
				"C/c",
				"C/c2",
			})
			So(packages.iosFiles, ShouldBeNil)
		})

		Convey("for a valid directory with exclusions", func() {
			excludeAll := []string{"C/", "nonexistent"}
			excludeMac := []string{"A/B/b2", "C/c2"}
			packages, err := makePackages("testdata/WalkDir", excludeAll, excludeMac)
			So(err, ShouldBeNil)
			So(packages.macFiles, ShouldResemble, []string{
				"A/B/b",
				"A/a",
			})
			So(packages.iosFiles, ShouldResemble, []string{
				"A/B/b2",
			})
		})

		Convey("for a nonexistent directory", func() {
			_, err := makePackages("testdata/nonexistent", nil, nil)
			So(err, ShouldNotBeNil)
		})
	})

}
