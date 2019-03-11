package step

import (
	"testing"

	"infra/appengine/sheriff-o-matic/som/client"
	"infra/appengine/test-results/model"
	"infra/monitoring/messages"

	"golang.org/x/net/context"

	bbpb "go.chromium.org/luci/buildbucket/proto"

	ptypesstruct "github.com/golang/protobuf/ptypes/struct"

	. "github.com/smartystreets/goconvey/convey"
)

type mockTestResults struct {
	fullResult *model.FullResult
	err error
}

func (m *mockTestResults) TestResults(ctx context.Context, master *messages.MasterLocation, builder, step string, number int64) (*model.FullResult, error){
	return m.fullResult, m.err
}

func (m *mockTestResults) GetTestResultHistory(ctx context.Context, master, builderName, stepName string) (*client.BuilderTestHistory, error) {
	return nil, nil
}

func TestTestResultBuildBucketAnalyzer(t *testing.T) {
	ctx := context.Background()

	Convey("not a test step", t, func() {
		a := &testResultBuildBucketAnalyzer{}
		res, err := a.Analyze(ctx, &bbpb.Step{
			Name: "this is not a test step. sorry.",
		}, nil)
		So(err, ShouldBeNil)
		So(res, ShouldBeEmpty)
	})

	Convey("is a test step", t, func() {
		t := true

		a := &testResultBuildBucketAnalyzer{
			&mockTestResults{
				fullResult: &model.FullResult{
					Tests: model.FullTest{
						"foo": &model.FullTestLeaf{
							Actual: []string{"FAIL"},
							Unexpected: &t,
						},
					},
				},
			},
		}
		res, err := a.Analyze(ctx, &bbpb.Step{
			Name: "browser_tests",
		}, &bbpb.Build{
			Input: &bbpb.Build_Input{
				Properties: &ptypesstruct.Struct{
					Fields: map[string]*ptypesstruct.Value{
						"mastername": &ptypesstruct.Value{
							Kind: &ptypesstruct.Value_StringValue{
								StringValue: "asdasd",
							},
						},
						"buildername": &ptypesstruct.Value{
							Kind: &ptypesstruct.Value_StringValue{
								StringValue: "asdasd",
							},
						},
					},
				},
			},
		})
		So(err, ShouldBeNil)
		So(res, ShouldNotBeEmpty)
		So(len(res), ShouldEqual, 1)
		So(res[0].Kind(), ShouldEqual, testFailureKind)
	})
}
