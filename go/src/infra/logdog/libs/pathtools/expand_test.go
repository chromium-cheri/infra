// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pathtools

import (
	"errors"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

// Testing implementation of the UserHomeLookup interface.
type testUserHomeLookup struct {
	U string // The most recent username passed to GetUserHome.
	V string // The value to return.
	E error
}

// Implements UserHomeLookup
func (l *testUserHomeLookup) GetUserHome(username string) (string, error) {
	l.U = username
	return l.V, l.E
}

func TestExpand(t *testing.T) {
	Convey(`Using a test lookup struct`, t, func() {
		lookup := new(testUserHomeLookup)

		Reset(func() {
			lookup.U = ""
		})

		Convey(`Looking up a path with no expansion returns that path`, func() {
			path := filepath.Join("foo", "bar")
			value, err := Expand(path, lookup)
			So(err, ShouldBeNil)
			So(value, ShouldEqual, path)
		})

		Convey(`Looking up a path with a username resolves that user's home directory`, func() {
			path := filepath.Join("~testuser", "foo", "bar")
			lookup.V = "testuserhome"

			value, err := Expand(path, lookup)
			So(err, ShouldBeNil)
			So(value, ShouldEqual, filepath.Join("testuserhome", "foo", "bar"))
			So(lookup.U, ShouldEqual, "testuser")
		})

		Convey(`Looking up a path with no username resolves the current user's home directory`, func() {
			path := filepath.Join("~", "foo", "bar")
			lookup.V = "defaultuserhome"

			value, err := Expand(path, lookup)
			So(err, ShouldBeNil)
			So(value, ShouldEqual, filepath.Join("defaultuserhome", "foo", "bar"))
			So(lookup.U, ShouldEqual, "")
		})

		Convey(`Failure to resolve the user's home returns an error`, func() {
			path := filepath.Join("~", "foo", "bar")
			lookup.E = errors.New("Failure!")

			value, err := Expand(path, lookup)
			So(err, ShouldNotBeNil)
			So(value, ShouldEqual, "")
			So(lookup.U, ShouldEqual, "")
		})
	})

	Convey(`Specifying no lookup uses the default OS lookup`, t, func() {
		So(resolveLookup(nil), ShouldHaveSameTypeAs, new(osUserHomeLookup))
	})
}
