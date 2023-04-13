// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builtins

import (
	"context"
	"os"
	"testing"

	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/fsutils"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/spf13/afero"
)

func TestExecuteImport(t *testing.T) {
	Convey("Test execute import", t, func() {
		bctx := &builds.BuildContext{
			Context: context.Background(),
		}

		dst := fsutils.NewAferoMemMapFs()
		ectx := &actions.ExecutionContext{
			OutputDir: "out",
			Context:   context.WithValue(context.Background(), actions.TargetFSKey, dst),

			Stdout: os.Stdout,
			Stderr: os.Stderr,
		}

		Convey("Test import files", func() {
			a, err := ImportTargets{
				"test1":     {Source: "/path/to/host1"},
				"dir/test2": {Source: "/path/to/host2"},
			}.Generate(bctx)
			So(err, ShouldBeNil)

			_, err = actions.Execute(ectx, a)
			So(err, ShouldBeNil)

			dst := dst.(afero.Symlinker)

			lnk, err := dst.ReadlinkIfPossible("out/test1")
			So(err, ShouldBeNil)
			So(lnk, ShouldEqual, "/path/to/host1")

			lnk, err = dst.ReadlinkIfPossible("out/dir/test2")
			So(err, ShouldBeNil)
			So(lnk, ShouldEqual, "/path/to/host2")
		})

		Convey("Test version change", func() {
			a, err := ImportTargets{
				"test1": {
					Source:  "/path/to/host1",
					Version: "v1",
				},
				"dir/test2": {
					Source: "/path/to/host2",
				},
			}.Generate(bctx)
			So(err, ShouldBeNil)

			drv1, err := actions.Execute(ectx, a)
			So(err, ShouldBeNil)

			a, err = ImportTargets{
				"test1":     {Source: "/path/to/host1", Version: "v2"},
				"dir/test2": {Source: "/path/to/host2"},
			}.Generate(bctx)
			So(err, ShouldBeNil)

			drv2, err := actions.Execute(ectx, a)
			So(err, ShouldBeNil)

			So(drv1.ID(), ShouldNotEqual, drv2.ID())
		})

		Convey("Test sorce change", func() {
			a, err := ImportTargets{
				"test1":     {Source: "/path/to/host1/a"},
				"dir/test2": {Source: "/path/to/host2"},
			}.Generate(bctx)
			So(err, ShouldBeNil)

			drv1, err := actions.Execute(ectx, a)
			So(err, ShouldBeNil)

			a, err = ImportTargets{
				"test1":     {Source: "/path/to/host1/b"},
				"dir/test2": {Source: "/path/to/host2"},
			}.Generate(bctx)
			So(err, ShouldBeNil)

			drv2, err := actions.Execute(ectx, a)
			So(err, ShouldBeNil)

			So(drv1.ID(), ShouldNotEqual, drv2.ID())
		})
	})
}
