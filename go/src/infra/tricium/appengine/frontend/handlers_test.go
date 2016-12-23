// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"testing"

	ds "github.com/luci/gae/service/datastore"
	. "github.com/smartystreets/goconvey/convey"

	"golang.org/x/net/context"
)

func TestAnalyzeRequest(t *testing.T) {
	Convey("Test Environment", t, func() {
		c := memory.Use(context.Background())

		Convey("Send analyze request", func() {
			id, err := analyze(c)
			So(err, ShouldBeNil)

			Convey("Check Run tracked", func() {

			})
		})

	})
}
