// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package types

import (
	"flag"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSessionAsFlag(t *testing.T) {
	Convey(`Given an FlagSet configured with a SessionName flag`, t, func() {
		var session SessionName
		fs := flag.NewFlagSet("test", flag.PanicOnError)
		fs.Var(&session, "session", "The session name.")

		Convey(`When the session flag is set to "test"`, func() {
			fs.Parse([]string{"-session", "test"})

			Convey(`The session variable should be populated with "test".`, func() {
				So(session, ShouldEqual, "test")
			})
		})
	})
}

func TestStreamNameAsFlag(t *testing.T) {
	Convey(`Given an FlagSet configured with a StreamName flag`, t, func() {
		var stream StreamName
		fs := flag.NewFlagSet("test", flag.PanicOnError)
		fs.Var(&stream, "stream", "The stream name.")

		Convey(`When the stream flag is set to "test"`, func() {
			fs.Parse([]string{"-stream", "test"})

			Convey(`The stream variable should be populated with "test".`, func() {
				So(stream, ShouldEqual, "test")
			})
		})
	})
}
