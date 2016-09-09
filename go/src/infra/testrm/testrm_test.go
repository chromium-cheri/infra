// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testrm

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	// "github.com/luci/luci-go/common/clock/testclock"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/logging/gologger"
	"golang.org/x/net/context"

	. "github.com/smartystreets/goconvey/convey"
)

func TestRmrec(t *testing.T) {
	ctx := context.Background()
	// ctx, tc := testclock.UseTime(ctx, testclock.TestRecentTimeUTC)
	ctx = gologger.StdConfig.Use(ctx)

	Convey("Delete a directory", t, func() {
		tempDir, err := ioutil.TempDir("", "cleanup_disk-")
		So(err, ShouldBeNil)
		defer func() {
			logging.Infof(ctx, "Deleting %s", tempDir)
			if err := os.RemoveAll(tempDir); err != nil {
				logging.Errorf(ctx, "Failed to delete %s: %s", tempDir, err)
			}
		}()

		Convey("Using rmrec", func() {
			path := filepath.Join(tempDir, "dir")
			os.MkdirAll(filepath.Join(path, "subdir"), os.ModePerm)
			err := rmrec(ctx, path)
			So(err, ShouldBeNil)

			_, err = os.Stat(path)
			So(err, ShouldNotBeNil)
			So(os.IsNotExist(err), ShouldBeTrue)
		})

		Convey("Lstat everything and RemoveAll", func() {
			path := filepath.Join(tempDir, "dir")
			subpath := filepath.Join(path, "subdir")
			os.MkdirAll(subpath, os.ModePerm)
			_, err := os.Lstat(path)
			So(err, ShouldBeNil)
			_, err = os.Lstat(subpath)
			So(err, ShouldBeNil)

			So(os.RemoveAll(path), ShouldBeNil)

			_, err = os.Stat(path)
			So(err, ShouldNotBeNil)
			So(os.IsNotExist(err), ShouldBeTrue)
		})

		Convey("Readdirnames top level only and RemoveAll", func() {
			path := filepath.Join(tempDir, "dir")
			subpath := filepath.Join(path, "subdir")
			os.MkdirAll(subpath, os.ModePerm)
			f, err := os.Open(path)
			defer f.Close()

			So(err, ShouldBeNil)
			elems, err := f.Readdirnames(0)
			So(err, ShouldBeNil)
			So(len(elems), ShouldEqual, 1)
			So(err, ShouldBeNil)

			So(os.RemoveAll(path), ShouldBeNil)

			_, err = os.Stat(path)
			So(err, ShouldNotBeNil)
			So(os.IsNotExist(err), ShouldBeTrue)
		})

		Convey("Readdirnames, close the file, and RemoveAll", func() {
			path := filepath.Join(tempDir, "dir")
			subpath := filepath.Join(path, "subdir")
			os.MkdirAll(subpath, os.ModePerm)
			f, err := os.Open(path)
			So(err, ShouldBeNil)

			elems, err := f.Readdirnames(0)
			So(err, ShouldBeNil)
			So(len(elems), ShouldEqual, 1)
			So(err, ShouldBeNil)

			So(f.Close(), ShouldBeNil)

			So(os.RemoveAll(path), ShouldBeNil)

			_, err = os.Stat(path)
			So(err, ShouldNotBeNil)
			So(os.IsNotExist(err), ShouldBeTrue)
		})
	})
}
