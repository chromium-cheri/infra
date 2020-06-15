// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"

	"fmt"
	"time"

	"cloud.google.com/go/bigquery"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/result_flow"
	"go.chromium.org/luci/auth/client/authcli"
	lbq "go.chromium.org/luci/common/bq"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/logging"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/result_flow/internal/bb"
	"infra/cros/cmd/result_flow/internal/bq"
	"infra/cros/cmd/result_flow/internal/message"
	"infra/cros/cmd/result_flow/internal/site"
	"infra/cros/cmd/result_flow/internal/transform"
)

// CTP subcommand: process a CTP build and uploads its metadata.
var CTP = &subcommands.Command{
	UsageLine: `ctp [FLAGS...]`,
	ShortDesc: "Upload CTP Build data to Bigquery",
	LongDesc: `ctp command catches a set of CTP builds, and
	uploads the build data to Bigquery in the format of
	test_platform/analytics/TestPlanRun.`,
	CommandRun: func() subcommands.CommandRun {
		c := &ctpFlowRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)

		c.Flags.StringVar(&c.inputPath, "input_json", "", "Path that contains JSON encoded test_platform.result_fow.CTPRequest")
		c.Flags.StringVar(&c.outputPath, "output_json", "", "Path to write JSON encoded test_platform.result_flow.CTPResponse to")
		return c
	},
}

type ctpFlowRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags

	inputPath  string
	outputPath string

	deadline time.Time
	source   *result_flow.Source
	target   *result_flow.Target
}

func (c *ctpFlowRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *ctpFlowRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.loadCTPReqeust(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	if d := c.deadline; !d.IsZero() {
		var c context.CancelFunc
		logging.Infof(ctx, "Running with deadline %s (current time: %s)", d, time.Now().UTC())
		ctx, c = context.WithDeadline(ctx, d)
		defer c()
	}
	s, err := c.runWithDeadline(ctx)
	werr := writeJSONPb(c.outputPath, &result_flow.CTPResponse{State: s})
	if err != nil {
		return err
	}
	return werr
}

func (c *ctpFlowRun) runWithDeadline(ctx context.Context) (result_flow.State, error) {
	ch := make(chan resultError, 1)
	go c.pipelineRun(ctx, ch)
	select {
	case <-ctx.Done():
		return result_flow.State_TIMED_OUT, fmt.Errorf("ctp command hit the deadline")
	case res := <-ch:
		return res.r, res.e
	}
}

func (c *ctpFlowRun) pipelineRun(ctx context.Context, ch chan resultError) {
	defer close(ch)
	mClient, err := message.NewClient(ctx, c.source.GetPubsub())
	if err != nil {
		ch <- resultError{result_flow.State_FAILED, err}
		return
	}
	defer mClient.Close()
	msgs, err := mClient.PullMessages()
	if err != nil {
		ch <- resultError{result_flow.State_FAILED, err}
		return
	}
	bIDs := message.ToBuildIDs(ctx, msgs)

	authOpts, err := c.authFlags.Options()
	if err != nil {
		ch <- resultError{result_flow.State_FAILED, err}
		return
	}
	bc, err := bb.NewResultFlowBBClient(
		ctx,
		c.source.GetBb(),
		c.source.GetFields(),
		authOpts,
	)
	if err != nil {
		ch <- resultError{result_flow.State_FAILED, err}
		return
	}
	builds, err := bc.GetTargetBuilds(bIDs)
	if err != nil {
		ch <- resultError{result_flow.State_FAILED, err}
		return
	}

	bqClient, err := bq.NewInserter(ctx, c.target.GetBq(), authOpts)
	if err != nil {
		ch <- resultError{result_flow.State_FAILED, err}
		return
	}

	for _, build := range builds {
		cBuild, err := transform.LoadRawBuildBucketResp(ctx, build)
		if err != nil || cBuild == nil {
			logging.Errorf(ctx, "Failed to extract data from build: %v", err)
			continue
		}
		if err := toBigquery(ctx, bqClient, cBuild); err != nil {
			logging.Errorf(ctx, "failed to upload build data to Bigquery: %v", err)
		}
	}
	bqClient.CloseAndDrain(ctx)
	if err = mClient.AckMessages(msgs); err != nil {
		ch <- resultError{result_flow.State_FAILED, err}
		return
	}
	ch <- resultError{result_flow.State_SUCCEEDED, nil}
}

func (c *ctpFlowRun) loadCTPReqeust() error {
	var (
		r   result_flow.CTPRequest
		err error
	)
	if err = readJSONPb(c.inputPath, &r); err != nil {
		return err
	}
	if c.source, err = verifySource(r.GetCtp()); err != nil {
		return err
	}
	if c.target, err = verifyTarget(r.GetTestPlanRun()); err != nil {
		return err
	}
	c.deadline = setDeadline(r.GetDeadline(), site.DefaultDeadlineSeconds)
	return nil
}

func toBigquery(ctx context.Context, c bq.Inserter, b transform.Build) error {
	var rows []bigquery.ValueSaver
	for _, t := range b.ToTestPlanRuns(ctx) {
		rows = append(rows, &lbq.Row{Message: t, InsertID: t.GetUid()})
	}
	return c.Insert(ctx, rows...)
}
