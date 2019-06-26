// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parse_test

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/cmd/cros_test_platform/internal/execution/internal/autotest/parse"
)

func TestFullSample(t *testing.T) {
	Convey("When parsing a maximal run_suite output example", t, func() {
		result, err := parse.RunSuite(fullSample)
		So(err, ShouldBeNil)
		So(result, ShouldNotBeNil)
		So(result, ShouldResemble, "asdf")
	})
}
