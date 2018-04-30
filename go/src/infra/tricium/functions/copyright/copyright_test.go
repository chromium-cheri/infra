// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"infra/tricium/api/v1"
)

// These tests read from files on the filesystem, so modifying the tests may
// require modifying the example test files.
const (
	goodBsd string = "test/src/good.cpp"
	goodMit string = "test/src/good_mit.cpp"
	badBsd  string = "test/src/bad.cpp"
	missing string = "test/src/missing.cpp"
	old     string = "test/src/old.cpp"
)

func TestCopyrightChecker(t *testing.T) {

	Convey("Correct BSD copyright", t, func() {
		So(checkCopyright(goodBsd), ShouldBeNil)
	})

	Convey("Correct MIT copyright", t, func() {
		So(checkCopyright(goodMit), ShouldBeNil)
	})

	Convey("Incorrect copyright", t, func() {
		c := checkCopyright(badBsd)
		So(c, ShouldNotBeNil)
		So(c, ShouldResemble, &tricium.Data_Comment{
			Category: "Copyright/Incorrect",
			Message: ("Incorrect copyright statement.\n" +
				"Use the following for BSD:\n" +
				"Copyright <year> The <group> Authors. All rights reserved.\n" +
				"Use of this source code is governed by a BSD-style license that can be\n" +
				"found in the LICENSE file.\n\n" +
				"Or the following for MIT: Copyright <year> The <group> Authors\n\n" +
				"Use of this source code is governed by a MIT-style\n" +
				"license that can be found in the LICENSE file or at\n" +
				"https://opensource.org/licenses/MIT"),
			Path:      badBsd,
			StartLine: 1,
			EndLine:   1,
			StartChar: 0,
			EndChar:   1,
			Url:       "https://chromium.googlesource.com/chromium/src/+/master/styleguide/c++/c++.md#file-headers",
		})
	})

	Convey("Missing copyright", t, func() {
		c := checkCopyright(missing)
		So(c, ShouldNotBeNil)
		So(c, ShouldResemble, &tricium.Data_Comment{
			Category: "Copyright/Missing",
			Message: ("Missing copyright statement.\n" +
				"Use the following for BSD:\n" +
				"Copyright <year> The <group> Authors. All rights reserved.\n" +
				"Use of this source code is governed by a BSD-style license that can be\n" +
				"found in the LICENSE file.\n\n" +
				"Or the following for MIT: Copyright <year> The <group> Authors\n\n" +
				"Use of this source code is governed by a MIT-style\n" +
				"license that can be found in the LICENSE file or at\n" +
				"https://opensource.org/licenses/MIT"),
			Path:      missing,
			StartLine: 1,
			EndLine:   1,
			StartChar: 0,
			EndChar:   1,
			Url:       "https://chromium.googlesource.com/chromium/src/+/master/styleguide/c++/c++.md#file-headers",
		})
	})

	Convey("Out-of-date copyright", t, func() {
		c := checkCopyright(old)
		So(c, ShouldNotBeNil)
		So(c, ShouldResemble, &tricium.Data_Comment{
			Category:  "Copyright/OutOfDate",
			Message:   "Out of date copyright statement (omit the (c) to update)",
			Path:      old,
			StartLine: 1,
			EndLine:   1,
			StartChar: 0,
			EndChar:   1,
			Url:       "https://chromium.googlesource.com/chromium/src/+/master/styleguide/c++/c++.md#file-headers",
		})
	})
}
