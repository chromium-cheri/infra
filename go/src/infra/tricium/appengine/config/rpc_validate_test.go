// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/api/v1"
)

func TestValidate(t *testing.T) {
	Convey("Test Environment", t, func() {

		Convey("Flattens implementation fields", func() {
			p1 := "Linux-32"
			p2 := "Linux-64"
			analyzers := []*tricium.Analyzer{
				{
					Impls: []*tricium.Impl{
						{
							Platforms: []string{
								p1,
								p2,
							},
							Cmd: &tricium.Cmd{
								Exec: "echo",
								Args: []string{
									"hello",
								},
							},
							Deadline: 3200,
						},
					},
				},
			}
			flatten(analyzers)
			So(len(analyzers[0].Impls), ShouldEqual, 2)
			So(len(analyzers[0].Impls[0].Platforms), ShouldEqual, 1)
			So(len(analyzers[0].Impls[1].Platforms), ShouldEqual, 1)
			So(analyzers[0].Impls[0].Platforms[0], ShouldEqual, p1)
			So(analyzers[0].Impls[1].Platforms[0], ShouldEqual, p2)
		})

		// TODO(emso): test merge
		// TODO(emso): test checks
	})
}
