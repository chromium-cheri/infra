package client

import (
	bbpb "go.chromium.org/luci/buildbucket/proto"

	"infra/appengine/test-results/model"
	"infra/monitoring/messages"

	"golang.org/x/net/context"
)

type StubBuildBucket struct {
	Latest []*bbpb.Build
	Err    error
}

func (bb *StubBuildBucket) LatestBuilds(ctx context.Context, builderIDs []*bbpb.BuilderID) ([]*bbpb.Build, error) {
	return bb.Latest, bb.Err
}

type StubFindIt struct {
	Result []*messages.FinditResult
	Err    error
}

func (fi *StubFindIt) Findit(ctx context.Context, master *messages.MasterLocation, builder string, buildNum int64, failedSteps []string) ([]*messages.FinditResult, error) {
	return fi.Result, fi.Err
}

type StubLogReader struct {
	Logs []string
	Err  error
}

func (lr *StubLogReader) StdioForStep(ctx context.Context, master *messages.MasterLocation, builder, step string, buildNum int64) ([]string, error) {
	return lr.Logs, lr.Err
}

type StubTestResults struct {
	FullResult         *model.FullResult
	BuilderTestHistory *BuilderTestHistory
	Err                error
}

func (tr *StubTestResults) TestResults(ctx context.Context, master *messages.MasterLocation, builderName, stepName string, buildNumber int64) (*model.FullResult, error) {
	return tr.FullResult, tr.Err
}

func (tr *StubTestResults) GetTestResultHistory(ctx context.Context, master, builderName, stepName string) (*BuilderTestHistory, error) {
	return tr.BuilderTestHistory, tr.Err
}
