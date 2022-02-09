package rpc

import (
	"sort"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"
	"go.chromium.org/luci/server/secrets"
	"go.chromium.org/luci/server/secrets/testsecrets"

	"infra/appengine/weetbix/internal/config"
	configpb "infra/appengine/weetbix/internal/config/proto"
	"infra/appengine/weetbix/internal/testutil"
	pb "infra/appengine/weetbix/proto/v1"
)

func TestProjects(t *testing.T) {
	Convey("Given a projects server", t, func() {

		ctx := testutil.SpannerTestContext(t)

		// For user identification and XSRF Tokens.
		ctx = authtest.MockAuthConfig(ctx)
		ctx = auth.WithState(ctx, &authtest.FakeState{
			Identity: "user:someone@example.com",
		})
		ctx = secrets.Use(ctx, &testsecrets.Store{})

		// Provides datastore implementation needed for project config.
		ctx = memory.Use(ctx)
		server := &server{}

		Convey("When a list of projects is provided", func() {
			//setup
			projectChromium := config.CreateDummyConfig()
			projectChrome := config.CreateDummyConfigWithKey("chrome")
			configs := make(map[string]*configpb.ProjectConfig)
			configs["chromium"] = projectChromium
			configs["chrome"] = projectChrome
			config.SetTestProjectConfig(ctx, configs)

			//run
			request := &pb.ListProjectsRequest{}
			projectsResponse, err := server.List(ctx, request)

			expected := &pb.ListProjectsResponse{Projects: []*pb.Project{
				{
					DisplayName: "Chrome",
					Key:         "chrome",
				},
				{
					DisplayName: "Chromium",
					Key:         "chromium",
				},
			}}

			sort.Slice(expected.Projects, func(i, j int) bool {
				return expected.Projects[i].Key < expected.Projects[j].Key
			})

			sort.Slice(projectsResponse.Projects, func(i, j int) bool {
				return projectsResponse.Projects[i].Key < projectsResponse.Projects[j].Key
			})

			//verify
			So(err, ShouldBeNil)
			So(projectsResponse, ShouldResembleProto, expected)
		})

		Convey("When a displayName is empty", func() {
			//setup
			emptyKeyProject := config.CreateDummyConfigWithKey("")
			configs := make(map[string]*configpb.ProjectConfig)
			configs["chrome"] = emptyKeyProject

			config.SetTestProjectConfig(ctx, configs)

			//run
			request := &pb.ListProjectsRequest{}
			projectsResponse, err := server.List(ctx, request)
			expected := &pb.ListProjectsResponse{Projects: []*pb.Project{
				{
					DisplayName: "Chrome",
					Key:         "chrome",
				},
			}}

			//verify
			So(err, ShouldBeNil)
			So(projectsResponse, ShouldResembleProto, expected)
		})

	})

}
