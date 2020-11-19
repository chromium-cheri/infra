package swarming

import (
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestDeployTaskCommand(t *testing.T) {
	t.Parallel()
	Convey("deployTaskCommand", t, func() {
		tc := &TaskCreator{
			LogdogService: "logdog://fake-logdog.appspot.com",
		}
		Convey("deployTaskCommand - Happy path", func() {
			actions := []string{"do-nothing", "do-something"}
			cmd := tc.deployTaskCommand(actions)
			So(cmd, ShouldContain, SSWPath)
			So(cmd, ShouldContain, "-actions")
			So(cmd, ShouldContain, strings.Join(actions, ","))
			So(cmd, ShouldContain, "-logdog-annotation-url")
			So(cmd, ShouldContain, tc.LogdogURL())
		})
		Convey("deployTaskCommand - Without actions", func() {
			cmd := tc.deployTaskCommand([]string{})
			So(cmd, ShouldContain, SSWPath)
			So(cmd, ShouldNotContain, "-actions")
			So(cmd, ShouldContain, "-logdog-annotation-url")
			So(cmd, ShouldContain, tc.LogdogURL())
		})
		Convey("deployTaskCommand - Without logdog", func() {
			tc.LogdogService = ""
			actions := []string{"do-nothing", "do-something"}
			cmd := tc.deployTaskCommand(actions)
			So(cmd, ShouldContain, SSWPath)
			So(cmd, ShouldContain, "-actions")
			So(cmd, ShouldContain, strings.Join(actions, ","))
			So(cmd, ShouldNotContain, "-logdog-annotation-url")
		})
	})
}
