// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package models

import (
	"testing"

	"github.com/smartystreets/goconvey/convey"
)

func TestRepository(t *testing.T) {
	r := Repository{}
	convey.Convey("Host/Repository", t, func() {
		convey.Convey("empty ID", func() {
			convey.So(
				r.GetHost(),
				convey.ShouldBeEmpty,
			)
			convey.So(
				r.GetRepository(),
				convey.ShouldBeEmpty,
			)
		})
		convey.Convey("invalid ID", func() {
			r.ID = "foo"
			convey.So(
				r.GetHost(),
				convey.ShouldBeEmpty,
			)
			convey.So(
				r.GetRepository(),
				convey.ShouldBeEmpty,
			)
		})
		convey.Convey("no dots", func() {
			r.ID = "foo/bar"
			convey.So(
				r.GetHost(),
				convey.ShouldEqual,
				"foo",
			)
			convey.So(
				r.GetRepository(),
				convey.ShouldEqual,
				"bar",
			)
		})
		convey.Convey("with dots", func() {
			r.ID = "foo.example.org/bar"
			convey.So(
				r.GetHost(),
				convey.ShouldEqual,
				"foo.example.org",
			)
			convey.So(
				r.GetRepository(),
				convey.ShouldEqual,
				"bar",
			)
		})
		convey.Convey("with subrepos", func() {
			r.ID = "foo.example.org/bar/baz/qux"
			convey.So(
				r.GetHost(),
				convey.ShouldEqual,
				"foo.example.org",
			)
			convey.So(
				r.GetRepository(),
				convey.ShouldEqual,
				"bar/baz/qux",
			)
		})
	})
}
