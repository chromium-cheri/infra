// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	cipd "go.chromium.org/luci/cipd/client/cipd/local"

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
			So(packages.macPackage.Package, ShouldEqual, "infra_internal/ios/xcode/mac")
			So(packages.iosPackage.Package, ShouldEqual, "infra_internal/ios/xcode/ios")
			So(packages.macPackage.Data, ShouldResemble, []cipd.PackageChunkDef{
				{VersionFile: ".xcode_versions/mac.cipd_version"},
				{File: "A/B/b"},
				{File: "A/B/b2"},
				{File: "A/a"},
				{File: "C/c"},
				{File: "C/c2"},
			})
			So(packages.macPackage.Package, ShouldEqual, "infra_internal/ios/xcode/mac")
			So(packages.iosPackage.Data, ShouldResemble, []cipd.PackageChunkDef{
				{VersionFile: ".xcode_versions/ios.cipd_version"},
			})
		})

		Convey("for a valid directory with exclusions", func() {
			excludeAll := []string{"C/", "nonexistent"}
			excludeMac := []string{"A/B/b2", "C/c2"}
			packages, err := makePackages("testdata/WalkDir", excludeAll, excludeMac)
			So(err, ShouldBeNil)
			So(packages.macPackage.Data, ShouldResemble, []cipd.PackageChunkDef{
				{VersionFile: ".xcode_versions/mac.cipd_version"},
				{File: "A/B/b"},
				{File: "A/a"},
			})
			So(packages.iosPackage.Data, ShouldResemble, []cipd.PackageChunkDef{
				{VersionFile: ".xcode_versions/ios.cipd_version"},
				{File: "A/B/b2"},
			})
		})

		Convey("for a nonexistent directory", func() {
			_, err := makePackages("testdata/nonexistent", nil, nil)
			So(err, ShouldNotBeNil)
		})
	})

}
