// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sortwrapper

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSortAndUniq(t *testing.T) {
	t.Parallel()
	Convey("sort empty slice", t, func() {
		s := []string{}

		So(DoAndUniq(s), ShouldResemble, s)
	})
	Convey("sort one element slice", t, func() {
		s := []string{"a"}
		So(DoAndUniq(s), ShouldResemble, s)
	})
	Convey("sort slice without duplications", t, func() {
		s := []string{"b", "a", "c"}
		So(DoAndUniq(s), ShouldResemble, []string{"a", "b", "c"})
	})
	Convey("sort slice with duplications", t, func() {
		s := []string{"b", "a", "c", "c", "c", "d", "d", "e"}
		So(DoAndUniq(s), ShouldResemble, []string{"a", "b", "c", "d", "e"})
	})
}
