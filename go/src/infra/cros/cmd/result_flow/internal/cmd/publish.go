// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/result_flow"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/google"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/result_flow/internal/message"
	"infra/cros/cmd/result_flow/internal/site"
)

// Publish subcommand pushes a build ID to Pub/Sub topic.
var Publish = &subcommands.Command{
	UsageLine: `publish [FLAGS...] BUILD_ID`,
	ShortDesc: "Publish a Build ID",
	LongDesc: `Publish a Build ID to assigned Pub/Sub topic.
The build ID is stored in the message attribute having "build-id" as the key, same
with Buildbucket's Pub/Sub message.`,
	CommandRun: func() subcommands.CommandRun {
		c := &publishRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)

		c.Flags.StringVar(&c.inputPath, "input_json", "", "Path that contains JSON encoded test_platform.result_flow.PublishRequest")
		c.Flags.StringVar(&c.outputPath, "output_json", "", "Path to write JSON encoded test_platform.result_flow.PublishResponse to")
		return c
	},
}

type publishRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags

	inputPath  string
	outputPath string

	buildID  int64
	deadline time.Time

	config *result_flow.PubSubConfig
}

func (c *publishRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	fmt.Fprintf(
		a.GetOut(),
		"Pushed build ID %d to projects/%s/topics/%s.\n",
		c.buildID, c.config.GetProject(), c.config.GetTopic())
	return 0
}

func (c *publishRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.loadPublishReqeust(); err != nil {
		return err
	}
	ctx := context.Background()
	if d := c.deadline; !d.IsZero() {
		var c context.CancelFunc
		logging.Infof(ctx, "Running with deadline %s (current time: %s)", d, time.Now().UTC())
		ctx, c = context.WithDeadline(ctx, d)
		defer c()
	}
	s, err := c.runner(ctx)
	werr := writeJSONPb(c.outputPath, &result_flow.PublishResponse{State: s})
	if err != nil {
		return err
	}
	return werr
}

func (c *publishRun) runner(ctx context.Context) (result_flow.PublishResponse_State, error) {
	type resultError struct {
		r result_flow.PublishResponse_State
		e error
	}
	var res resultError
	ch := make(chan resultError, 1)
	go func(ctx context.Context) {
		if err := message.PublishBuildID(ctx, c.buildID, c.config); err != nil {
			ch <- resultError{
				result_flow.PublishResponse_FAILED,
				errors.Annotate(err, "failed to publish build ID %d", c.buildID).Err(),
			}
		}
		ch <- resultError{result_flow.PublishResponse_SUCCEEDED, nil}
		close(ch)
	}(ctx)
	select {
	case <-ctx.Done():
		res = resultError{
			result_flow.PublishResponse_TIMED_OUT,
			fmt.Errorf("publish command hit the deadline"),
		}
	case res = <-ch:
	}
	return res.r, res.e
}

func (c *publishRun) loadPublishReqeust() error {
	var (
		r   result_flow.PublishRequest
		err error
	)
	if err = readJSONPb(c.inputPath, &r); err != nil {
		return err
	}
	if c.config, err = getPubSubConf(r); err != nil {
		return err
	}
	if r.GetBuildId() == 0 {
		return fmt.Errorf("Build ID should be set")
	}
	c.buildID = r.GetBuildId()
	if r.GetDeadline() != nil {
		c.deadline = google.TimeFromProto(r.GetDeadline())
	} else {
		c.deadline = time.Now().Add(time.Second * site.DefaultDeadlineSeconds)
	}
	return nil
}

func getPubSubConf(r result_flow.PublishRequest) (*result_flow.PubSubConfig, error) {
	var source *result_flow.Source
	if r.GetCtp() != nil {
		source = r.GetCtp()
	}
	if r.GetSkylab() != nil {
		source = r.GetSkylab()
	}
	if source == nil {
		return nil, fmt.Errorf("Either CTP or Skylab source should be set")
	}
	if source.GetPubsub().GetProject() == "" {
		return nil, fmt.Errorf("Pubsub project should be set")
	}
	if source.GetPubsub().GetTopic() == "" {
		return nil, fmt.Errorf("Pubsub topic should be set")
	}
	return source.GetPubsub(), nil
}
