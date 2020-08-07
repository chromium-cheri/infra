// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package models

import (
	"testing"
	"time"

	"github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/service/datastore"
)

func TestRepoID(t *testing.T) {
	convey.Convey("ToProperty", t, func() {
		convey.Convey("nothing set", func() {
			rID := &RepoID{}
			_, err := rID.ToProperty()
			convey.So(err, convey.ShouldBeError)
		})
		convey.Convey("host only", func() {
			rID := &RepoID{
				Host: "foo",
			}
			_, err := rID.ToProperty()
			convey.So(err, convey.ShouldBeError)
		})
		convey.Convey("repository only", func() {
			rID := &RepoID{
				Repository: "foo",
			}
			_, err := rID.ToProperty()
			convey.So(err, convey.ShouldBeError)
		})
		convey.Convey("minimal name", func() {
			rID := &RepoID{
				Host:       "f",
				Repository: "b",
			}
			ret, err := rID.ToProperty()
			convey.So(err, convey.ShouldBeNil)
			convey.So(ret.Value(), convey.ShouldEqual, "f/b")
		})
		convey.Convey("with subrepos", func() {
			rID := &RepoID{
				Host:       "foo.example.org",
				Repository: "bar/baz/qux",
			}
			ret, err := rID.ToProperty()
			convey.So(err, convey.ShouldBeNil)
			convey.So(ret.Value(), convey.ShouldEqual, "foo.example.org/bar/baz/qux")
		})
	})

	convey.Convey("FromProperty", t, func() {
		p := datastore.Property{}
		convey.Convey("nothing set", func() {
			p.SetValue("", true)
			rID := &RepoID{}
			err := rID.FromProperty(p)

			convey.So(err, convey.ShouldBeError)
			convey.So(rID.Host, convey.ShouldBeZeroValue)
			convey.So(rID.Repository, convey.ShouldBeZeroValue)
		})
		convey.Convey("host only", func() {
			p.SetValue("foo", true)
			rID := &RepoID{}
			err := rID.FromProperty(p)

			convey.So(err, convey.ShouldBeError)
			convey.So(rID.Host, convey.ShouldBeZeroValue)
			convey.So(rID.Repository, convey.ShouldBeZeroValue)
		})
		convey.Convey("host only with slash", func() {
			p.SetValue("foo/", true)
			rID := &RepoID{}
			err := rID.FromProperty(p)

			convey.So(err, convey.ShouldBeError)
			convey.So(rID.Host, convey.ShouldBeZeroValue)
			convey.So(rID.Repository, convey.ShouldBeZeroValue)
		})
		convey.Convey("repository only", func() {
			p.SetValue("/foo", true)
			rID := &RepoID{}
			err := rID.FromProperty(p)

			convey.So(err, convey.ShouldBeError)
			convey.So(rID.Host, convey.ShouldBeZeroValue)
			convey.So(rID.Repository, convey.ShouldBeZeroValue)
		})
		convey.Convey("minimal valid name", func() {
			p.SetValue("f/b", true)
			rID := &RepoID{}
			err := rID.FromProperty(p)

			convey.So(err, convey.ShouldBeNil)
			convey.So(rID.Host, convey.ShouldEqual, "f")
			convey.So(rID.Repository, convey.ShouldEqual, "b")
		})
		convey.Convey("with subrepos", func() {
			p.SetValue("foo.example.org/bar/baz/qux", true)
			rID := &RepoID{}
			err := rID.FromProperty(p)

			convey.So(err, convey.ShouldBeNil)
			convey.So(rID.Host, convey.ShouldEqual, "foo.example.org")
			convey.So(rID.Repository, convey.ShouldEqual, "bar/baz/qux")
		})
	})
}

func TestRepository(t *testing.T) {
	r := &Repository{}
	convey.Convey("indexing", t, func() {
		currentTime := time.Now()
		convey.Convey("not started", func() {
			convey.So(
				r.IsFullScanStalled(currentTime),
				convey.ShouldBeFalse,
			)
		})

		convey.Convey("started", func() {
			r.FullScanLock = currentTime
			convey.So(
				r.IsFullScanStalled(currentTime),
				convey.ShouldBeFalse,
			)
		})

		convey.Convey("expired", func() {
			r.FullScanLock = currentTime.Add(
				(RepositoryStaleIndexingDuration + time.Second) * -1)
			convey.So(
				r.IsFullScanStalled(currentTime),
				convey.ShouldBeFalse,
			)
		})

		convey.Convey("completed", func() {
			r.SetIndexingCompleted(currentTime)
			convey.So(
				r.IsFullScanStalled(currentTime),
				convey.ShouldBeFalse,
			)
		})
	})

}
