// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"net/http"

	"time"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/option"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/result_flow"
	"go.chromium.org/luci/auth/client/authcli"
	lucibq "go.chromium.org/luci/common/bq"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/logging"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/result_flow/internal/bb"
	"infra/cros/cmd/result_flow/internal/bq"
	"infra/cros/cmd/result_flow/internal/inventory"
	"infra/cros/cmd/result_flow/internal/message"
	"infra/cros/cmd/result_flow/internal/site"
	"infra/cros/cmd/result_flow/internal/transform"
)

// TestRunner subcommand pipes test runner build to analytics BQ table represented in the form
// of test_platform/analytics/[TestRun|TestCaseResult].
var TestRunner = &subcommands.Command{
	UsageLine: `test_runner [FLAGS...]`,
	ShortDesc: "Upload Test Runner Build data to Bigquery",
	LongDesc: `test_runner command catches a test runner build, and
	uploads the build data to Bigquery in the format of
	test_platform/analytics/[TestRun|TestCaseResult] proto.`,
	CommandRun: func() subcommands.CommandRun {
		c := &testRunnerFlowRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)

		c.Flags.StringVar(&c.inputPath, "input_json", "", "Path that contains JSON encoded test_platform.result_fow.TestRunnerRequest")
		c.Flags.StringVar(&c.outputPath, "output_json", "", "Path to write JSON encoded test_platform.result_flow.TestRunnerResponse to")
		return c
	},
}

type testRunnerFlowRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags

	inputPath  string
	outputPath string

	deadline       time.Time
	source         *result_flow.Source
	testRun        *result_flow.Target
	testCaseResult *result_flow.Target

	clientOpts option.ClientOption
	httpClient *http.Client
}

func (c *testRunnerFlowRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *testRunnerFlowRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.loadTestRunnerRequest(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)

	authOpts, err := c.authFlags.Options()
	if err != nil {
		return err
	}
	if c.clientOpts, err = newGRPCClientOptions(ctx, authOpts); err != nil {
		return err
	}
	if c.httpClient, err = newHTTPClient(ctx, authOpts); err != nil {
		return err
	}

	var cf context.CancelFunc
	logging.Infof(ctx, "Running with deadline %s (current time: %s)", c.deadline.UTC(), time.Now().UTC())
	ctx, cf = context.WithDeadline(ctx, c.deadline)
	defer cf()

	s, err := runWithDeadline(
		ctx,
		func(ch chan state) {
			c.pipelineRun(ctx, ch)
		},
	)
	werr := writeJSONPb(c.outputPath, &result_flow.TestRunnerResponse{State: s})
	if err != nil {
		return err
	}
	return werr
}

func (c *testRunnerFlowRun) pipelineRun(ctx context.Context, ch chan state) {
	defer close(ch)

	mClient, err := message.NewClient(ctx, c.source.GetPubsub(), c.clientOpts)
	if err != nil {
		ch <- state{result_flow.State_FAILED, err}
		return
	}
	defer mClient.Close()
	msgs, err := mClient.PullMessages(ctx)
	if err != nil {
		ch <- state{result_flow.State_FAILED, err}
		return
	}
	mBuildID := message.MapParentUID(ctx, msgs)
	bc, err := bb.NewClient(
		ctx,
		c.source.GetBb(),
		c.source.GetFields(),
		c.httpClient,
	)
	if err != nil {
		ch <- state{result_flow.State_FAILED, err}
		return
	}
	builds, err := bc.GetTargetBuilds(ctx, getBuildIDs(mBuildID))
	if err != nil {
		ch <- state{result_flow.State_FAILED, err}
		return
	}

	bqTestRunClient, err := bq.NewInserter(ctx,
		bq.Options{
			Target:     c.testRun.GetBq(),
			HTTPClient: c.httpClient,
		},
	)
	if err != nil {
		ch <- state{result_flow.State_FAILED, err}
		return
	}
	defer bqTestRunClient.Close()

	bqTestCaseClient, err := bq.NewInserter(ctx,
		bq.Options{
			Target:     c.testCaseResult.GetBq(),
			HTTPClient: c.httpClient,
		},
	)
	if err != nil {
		ch <- state{result_flow.State_FAILED, err}
		return
	}
	defer bqTestCaseClient.Close()

	invC := inventory.NewInventoryClient(c.httpClient, site.InvHostName)

	for _, build := range builds {
		runner, err := transform.LoadTestRunnerBuildBucketResp(
			ctx,
			mBuildID[build.Id],
			build, c.source.GetBb(),
			invC,
		)
		if err != nil {
			logging.Errorf(ctx, "failed to extract data from build: %v", err)
			continue
		}
		if err = bqTestRunClient.Insert(ctx, toTestRunRow(ctx, runner)); err != nil {
			logging.Errorf(ctx, "failed to upload TestRun data to Bigquery: %v", err)
		}
		if err = bqTestCaseClient.Insert(ctx, toTestCaseRows(ctx, runner)...); err != nil {
			logging.Errorf(ctx, "failed to upload TestCaseResult data to Bigquery: %v", err)
		}
	}
	bqTestRunClient.CloseAndDrain(ctx)
	bqTestCaseClient.CloseAndDrain(ctx)
	if err = mClient.AckMessages(ctx, msgs); err != nil {
		ch <- state{result_flow.State_FAILED, err}
		return
	}
	ch <- state{result_flow.State_SUCCEEDED, nil}
}

func getBuildIDs(m map[int64]string) []int64 {
	var res []int64
	for b := range m {
		res = append(res, b)
	}
	return res
}

func (c *testRunnerFlowRun) loadTestRunnerRequest() error {
	var (
		r   result_flow.TestRunnerRequest
		err error
	)
	if err = readJSONPb(c.inputPath, &r); err != nil {
		return err
	}
	if c.source, err = verifySource(r.GetTestRunner()); err != nil {
		return err
	}
	if c.testRun, err = verifyTarget(r.GetTestRun()); err != nil {
		return err
	}
	if c.testCaseResult, err = verifyTarget(r.GetTestCase()); err != nil {
		return err
	}
	c.deadline = getDeadline(r.GetDeadline(), site.DefaultDeadlineSeconds)
	return nil
}

func toTestRunRow(ctx context.Context, b transform.TestRunResult) bigquery.ValueSaver {
	row := b.ToTestRun(ctx)
	return &lucibq.Row{Message: row, InsertID: fmt.Sprintf("%d", row.GetBuildId())}
}

func toTestCaseRows(ctx context.Context, b transform.TestRunResult) []bigquery.ValueSaver {
	var rows []bigquery.ValueSaver
	for _, t := range b.ToTestCaseResults(ctx) {
		rows = append(rows, &lucibq.Row{Message: t, InsertID: t.GetUid()})
	}
	return rows
}
