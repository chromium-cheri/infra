// +build windows

package main

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestConvertPathSlashesWindows(t *testing.T) {
	Convey("Convert path with forward slashes", t, func() {
		p := "\\test\\path\\"

		Convey("On Windows", func() {
			r := convertPathToForwardSlashes(p)

			Convey("The path should have forward slashes", func() {
				So(r, ShouldEqual, "/test/path/")
			})
		})
	})
}
func TestShellSplitWindows(t *testing.T) {
	Convey("Split cmd line string to parsed list of args", t, func() {
		cmd := "hello this is a \"test hi\""

		Convey("On Windows", func() {
			r := shellSplit(cmd)

			Convey("The result should have 5 arguments", func() {
				So(len(r), ShouldEqual, 5)
			})
		})
	})
}
