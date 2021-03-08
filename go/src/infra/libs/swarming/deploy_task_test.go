package swarming

import (
	"fmt"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestDeployTaskCommand(t *testing.T) {
	t.Parallel()
	Convey("deployTaskCommand", t, func() {
		tc := &TaskCreator{
			session:       "TestSession",
			LogdogService: "logdog://fake-logdog.appspot.com",
			LUCIProject:   "chromeos",
		}
		logdogURLPrefix := fmt.Sprintf("logdog://%s/%s/", tc.LogdogService, tc.LUCIProject)
		Convey("deployTaskCommand - Happy path", func() {
			actions := []string{"do-nothing", "do-something"}
			cmd := strings.Join(tc.deployTaskCommand(actions), " ")
			So(cmd, ShouldContainSubstring, SSWPath)
			So(cmd, ShouldContainSubstring, "-actions")
			So(cmd, ShouldContainSubstring, strings.Join(actions, ","))
			So(cmd, ShouldContainSubstring, "-logdog-annotation-url")
			So(cmd, ShouldContainSubstring, logdogURLPrefix)
		})
		Convey("deployTaskCommand - Without actions", func() {
			cmd := strings.Join(tc.deployTaskCommand([]string{}), " ")
			So(cmd, ShouldContainSubstring, SSWPath)
			So(cmd, ShouldNotContainSubstring, "-actions")
			So(cmd, ShouldContainSubstring, "-logdog-annotation-url")
			So(cmd, ShouldContainSubstring, logdogURLPrefix)
		})
		Convey("deployTaskCommand - Without logdog", func() {
			tc.LogdogService = ""
			actions := []string{"do-nothing", "do-something"}
			cmd := strings.Join(tc.deployTaskCommand(actions), " ")
			So(cmd, ShouldContainSubstring, SSWPath)
			So(cmd, ShouldContainSubstring, "-actions")
			So(cmd, ShouldContainSubstring, strings.Join(actions, ","))
			So(cmd, ShouldNotContainSubstring, "-logdog-annotation-url")
		})
	})
}

func TestDeployDUTTask(t *testing.T) {
	t.Parallel()
	Convey("deployDutTask", t, func() {
		tc := &TaskCreator{
			session:                "TestSession",
			LogdogService:          "fake-logdog.appspot.com",
			LUCIProject:            "chromeos",
			SwarmingServiceAccount: "testServiceAccount@testmail.com",
		}
		logdogURLPrefix := fmt.Sprintf("logdog://%s/%s/", tc.LogdogService, tc.LUCIProject)
		Convey("deployDUTTask - Happy path", func() {
			req := tc.deployDUTTask("test-1", "testDUT", "testPool", "testUser", 30, []string{"reboot"}, []string{"test:yes"}, map[string]string{"bluetooth": "NO"})
			So(req.EvaluateOnly, ShouldBeFalse)
			So(req.Name, ShouldEqual, "Deploy")
			So(req.Priority, ShouldEqual, DeployTaskPriority)
			tags := strings.Join(req.Tags, "|")
			So(tags, ShouldContainSubstring, "task:Deploy")
			So(tags, ShouldContainSubstring, "admin_session:TestSession")
			So(tags, ShouldContainSubstring, "deploy_task:testDUT")
			So(tags, ShouldContainSubstring, "log_location:"+logdogURLPrefix)
			So(req.TaskSlices, ShouldHaveLength, 1)
			cmd := strings.Join(req.TaskSlices[0].Properties.Command, "|")
			So(cmd, ShouldContainSubstring, SSWPath)
			So(cmd, ShouldContainSubstring, "-actions")
			So(cmd, ShouldContainSubstring, "-logdog-annotation-url")
			So(cmd, ShouldContainSubstring, logdogURLPrefix)
			So(req.User, ShouldEqual, "testUser")
			So(req.ServiceAccount, ShouldEqual, "testServiceAccount@testmail.com")
		})
		Convey("deployDUTTask - Missing logdog service and actions", func() {
			tc.LogdogService = ""
			req := tc.deployDUTTask("test-1", "testDUT", "testPool", "testUser", 30, []string{}, []string{}, nil)
			So(req.EvaluateOnly, ShouldBeFalse)
			So(req.Name, ShouldEqual, "Deploy")
			So(req.Priority, ShouldEqual, DeployTaskPriority)
			tags := strings.Join(req.Tags, "|")
			So(tags, ShouldContainSubstring, "task:Deploy")
			So(tags, ShouldContainSubstring, "admin_session:TestSession")
			So(tags, ShouldContainSubstring, "deploy_task:testDUT")
			So(tags, ShouldNotContainSubstring, "log_location:"+logdogURLPrefix)
			So(req.TaskSlices, ShouldHaveLength, 1)
			cmd := strings.Join(req.TaskSlices[0].Properties.Command, "|")
			So(cmd, ShouldContainSubstring, SSWPath)
			So(cmd, ShouldNotContainSubstring, "-actions")
			So(cmd, ShouldNotContainSubstring, "-logdog-annotation-url")
			So(cmd, ShouldNotContainSubstring, logdogURLPrefix)
			So(req.User, ShouldEqual, "testUser")
			So(req.ServiceAccount, ShouldEqual, "testServiceAccount@testmail.com")
		})
	})
}
