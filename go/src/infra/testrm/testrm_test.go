// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testrm

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestRmrec(t *testing.T) {
	Convey("Delete a directory", t, func() {
		tempDir, err := ioutil.TempDir("", "cleanup_disk-")
		So(err, ShouldBeNil)
		defer os.RemoveAll(tempDir)

		Convey("First time: deep", func() {
			path := filepath.Join(tempDir, "dir")
			os.MkdirAll(filepath.Join(path, "subdir"), 0700)
			err := rmrec(path)
			So(err, ShouldBeNil)

			_, err = os.Stat(path)
			So(err, ShouldNotBeNil)
			So(os.IsNotExist(err), ShouldBeTrue)
		})
	})
}
