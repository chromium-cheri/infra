// Copyright 2023 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crostoolrunner

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestValidate(t *testing.T) {
	t.Parallel()

	Convey("CTR cipd validate without version", t, func() {
		ctx := context.Background()
		ctrCipd := CtrCipdInfo{}
		err := ctrCipd.Validate(ctx)
		So(err, ShouldNotBeNil)
	})

	Convey("CTR cipd validate with version", t, func() {
		ctx := context.Background()
		ctrCipd := CtrCipdInfo{Version: "Version1234"}
		err := ctrCipd.Validate(ctx)
		So(err, ShouldBeNil)
	})
}

func TestEnsure(t *testing.T) {
	t.Parallel()

	Convey("CTR cipd ensure error without version", t, func() {
		ctx := context.Background()
		ctrCipd := CtrCipdInfo{}
		err := ctrCipd.ensure(ctx)
		So(err, ShouldNotBeNil)
	})

	Convey("CTR cipd ensure success", t, func() {
		ctx := context.Background()
		ctrCipd := CtrCipdInfo{Version: "prod"}
		err := ctrCipd.ensure(ctx)
		So(err, ShouldBeNil)
	})
}

func TestInitialize(t *testing.T) {
	t.Parallel()

	Convey("CTR cipd initialize with already initialized package", t, func() {
		ctx := context.Background()
		ctrCipd := CtrCipdInfo{}
		ctrCipd.IsInitialized = true
		err := ctrCipd.Initialize(ctx)
		So(err, ShouldBeNil)
	})

	Convey("CTR cipd initialize with validation error", t, func() {
		ctx := context.Background()
		ctrCipd := CtrCipdInfo{}
		err := ctrCipd.Initialize(ctx)
		So(err, ShouldNotBeNil)
	})

	Convey("CTR cipd initialize with ensure error", t, func() {
		ctx := context.Background()
		ctrCipd := CtrCipdInfo{Version: "invalidversion"}
		err := ctrCipd.Initialize(ctx)
		So(err, ShouldNotBeNil)
	})

	Convey("CTR cipd initialize success", t, func() {
		ctx := context.Background()
		ctrCipd := CtrCipdInfo{Version: "prod"}
		err := ctrCipd.Initialize(ctx)
		So(err, ShouldBeNil)
	})

}
