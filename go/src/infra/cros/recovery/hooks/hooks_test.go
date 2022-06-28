// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hooks

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func Test(t *testing.T) {
	t.Parallel()
	Convey("simple hook tests", t, func() {
		ctx := context.Background()
		So(GetBeforeHook(ctx), ShouldResemble, doNothing{})
		So(IsDoNothingHook(GetBeforeHook(ctx)), ShouldBeTrue)
		So(GetAfterHook(ctx), ShouldResemble, doNothing{})
		So(IsDoNothingHook(GetAfterHook(ctx)), ShouldBeTrue)
	})
}
