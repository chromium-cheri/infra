package analyzer

import (
	"encoding/json"
	"net/url"
	"testing"

	"golang.org/x/net/context"

	"infra/monitoring/messages"

	"infra/monitoring/client"
	"infra/monitoring/client/test/mock_proto"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/common/logging/gologger"
	milo "go.chromium.org/luci/milo/api/proto"
)

func TestGetVersionNumberFromConfigure(t *testing.T) {
	Convey("TestGetVersionNumberFromConfigure", t, func() {
		Convey("no configure", func() {
			b := &messages.Build{
				Steps: []messages.Step{
					{
						Name: "foobar",
					},
				},
			}

			_, err := getVersionNumberFromConfigure(b)
			So(err, ShouldNotBeNil)
		})

		Convey("has configure", func() {
			b := &messages.Build{
				Steps: []messages.Step{
					{
						Name: "Configure",
						Text: []string{
							"Version: 22.0.blah",
						},
					},
				},
			}

			version, err := getVersionNumberFromConfigure(b)
			So(err, ShouldBeNil)
			So(version, ShouldEqual, "22.0")
		})
	})
}

func TestGetVersionNumberFromProperties(t *testing.T) {
	Convey("TestGetVersionNumberFromProperties", t, func() {
		Convey("no configure", func() {
			b := &messages.Build{
				Steps: []messages.Step{
					{
						Name: "foobar",
					},
				},
			}

			_, err := getVersionNumberFromProperties(b)
			So(err, ShouldNotBeNil)
		})

		Convey("has chrome_version property", func() {
			b := &messages.Build{
				Properties: [][]interface{}{
					[]interface{}{"chrome_version", "22.0.blah", "buildbucket"},
				},
			}

			version, err := getVersionNumberFromProperties(b)
			So(err, ShouldBeNil)
			So(version, ShouldEqual, "22.0")
		})
	})
}

func TestOfficialImportantFailures(t *testing.T) {
	Convey("TestOfficialImportantFailures", t, func() {
		buildMsg := &messages.Build{
			Number: 2,
			Steps: []messages.Step{
				{
					Name: "Configure",
					Text: []string{
						"Version: 22.0.3",
					},
				},
				{
					Results: []interface{}{
						3,
					},
					IsFinished: true,
				},
			},
			SourceStamp: messages.SourceStamp{Changes: []messages.Change{}},
		}
		a := newTestAnalyzer(0, 10)

		Convey("basic", func() {
			masterURL, _ := url.Parse("http://master/")
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			buildbotClient := mock_proto.NewMockBuildbotServer(ctrl)
			buildInfoClient := mock_proto.NewMockBuildInfoServer(ctrl)
			// register buildbotClient some how in ctx.
			ctx := context.Background()
			ctx = gologger.StdConfig.Use(ctx)
			ctx = client.WithBuildbot(ctx, buildbotClient)
			ctx = client.WithBuildInfo(ctx, buildInfoClient)
			ctx = client.WithMilo(ctx)

			buildData, err := json.Marshal(buildMsg)
			So(err, ShouldBeNil)

			buildbotClient.EXPECT().GetBuildbotBuildJSON(gomock.Any(), gomock.Any()).Return(
				&milo.BuildbotBuildJSON{Data: buildData}, nil)
			// TODO(remove this redundant call by changing stepFailures signature to take whole build message.
			buildbotClient.EXPECT().GetBuildbotBuildJSON(gomock.Any(), gomock.Any()).Return(
				&milo.BuildbotBuildJSON{Data: buildData}, nil)

			masterLoc := &messages.MasterLocation{*masterURL}
			failures, err := a.officialImportantFailures(ctx, masterLoc, "", []int64{1})
			So(err, ShouldBeNil)
			// ShoudlResemble problem:
			// So([]interface{}{int(3)}, ShouldResemble, []interface{}{int(3)}) returns false.
			// Workaround: nil out Results fields.
			failures[0].Step.Results = nil
			failures[0].Build.Steps[0].Results = nil
			failures[0].Build.Steps[1].Results = nil
			buildMsg.Steps[0].Results = nil
			buildMsg.Steps[1].Results = nil

			So(*failures[0], ShouldResemble, messages.BuildStep{
				Master: masterLoc,
				Build:  buildMsg,
				Step:   &buildMsg.Steps[1],
			})

		})
	})
}
