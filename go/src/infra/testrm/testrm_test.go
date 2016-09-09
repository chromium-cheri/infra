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

		Convey("First time", func() {
			path := filepath.Join(tempDir, "dir")
			os.MkdirAll(filepath.Join(path, "subdir"), os.ModePerm)
			err := rmrec(ctx, path)
			So(err, ShouldBeNil)

			_, err = os.Stat(path)
			So(err, ShouldNotBeNil)
			So(os.IsNotExist(err), ShouldBeTrue)
		})

		Convey("Second time", func() {
			path := filepath.Join(tempDir, "dir")
			os.MkdirAll(filepath.Join(path, "subdir"), os.ModePerm)
			err := rmrec(ctx, path)
			So(err, ShouldBeNil)

			_, err = os.Stat(path)
			So(err, ShouldNotBeNil)
			So(os.IsNotExist(err), ShouldBeTrue)
		})

		Convey("Third time's a charm", func() {
			path := filepath.Join(tempDir, "dir")
			os.MkdirAll(filepath.Join(path, "subdir"), os.ModePerm)
			err := rmrec(ctx, path)
			So(err, ShouldBeNil)

			_, err = os.Stat(path)
			So(err, ShouldNotBeNil)
			So(os.IsNotExist(err), ShouldBeTrue)
		})
	})
}
