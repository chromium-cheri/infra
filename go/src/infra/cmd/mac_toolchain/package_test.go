// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"io/ioutil"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v2"

	cipd "go.chromium.org/luci/cipd/client/cipd/local"

	. "github.com/smartystreets/goconvey/convey"
)

func TestMakePackages(t *testing.T) {
	t.Parallel()

	Convey("makePackages works", t, func() {
		Convey("for a valid directory without exclusions", func() {
			packages, err := makePackages("testdata/WalkDir", nil, nil)
			So(err, ShouldBeNil)
			So(packages["mac"].Package, ShouldEqual, "infra_internal/ios/xcode/mac")
			So(packages["ios"].Package, ShouldEqual, "infra_internal/ios/xcode/ios")
			So(packages["mac"].Data, ShouldResemble, []cipd.PackageChunkDef{
				{VersionFile: ".xcode_versions/mac.cipd_version"},
				{File: "A/B/b"},
				{File: "A/B/b2"},
				{File: "A/a"},
				{File: "C/c"},
				{File: "C/c2"},
			})
			So(packages["mac"].Package, ShouldEqual, "infra_internal/ios/xcode/mac")
			So(packages["ios"].Data, ShouldResemble, []cipd.PackageChunkDef{
				{VersionFile: ".xcode_versions/ios.cipd_version"},
			})
		})

		Convey("for a valid directory with exclusions", func() {
			excludeAll := []string{"C/", "nonexistent"}
			excludeMac := []string{"A/B/b2", "C/c2"}
			packages, err := makePackages("testdata/WalkDir", excludeAll, excludeMac)
			So(err, ShouldBeNil)
			So(packages["mac"].Data, ShouldResemble, []cipd.PackageChunkDef{
				{VersionFile: ".xcode_versions/mac.cipd_version"},
				{File: "A/B/b"},
				{File: "A/a"},
			})
			So(packages["ios"].Data, ShouldResemble, []cipd.PackageChunkDef{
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

func TestUploadCipdPackages(t *testing.T) {
	t.Parallel()

	Convey("uploadCipdPackages works", t, func() {
		packages := Packages{
			"a": {Package: "path/a", Data: []cipd.PackageChunkDef{}},
			"b": {Package: "path/b", Data: []cipd.PackageChunkDef{}},
		}
		uploadFn := func(path string) error {
			name := filepath.Base(path)
			So(strings.HasSuffix(name, ".yaml"), ShouldBeTrue)
			name = name[:len(name)-len(".yaml")]
			data, err := ioutil.ReadFile(path)
			So(err, ShouldBeNil)
			var p cipd.PackageDef
			err = yaml.Unmarshal(data, &p)
			So(err, ShouldBeNil)
			So(p, ShouldResemble, packages[name])
			return nil
		}

		Convey("for valid package definitions", func() {
			err := uploadCipdPackages(packages, uploadFn)
			So(err, ShouldBeNil)
		})
	})
}
