// Copyright 2020 The Chromium Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cli

import (
	"context"
	"fmt"
	"infra/chromeperf/pinpoint/proto"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
)

type generateBatchSummary struct {
	baseCommandRun
	presetsMixin
	batch_id string
}

type changeCfg struct {
	commit, change string
	extra_args     []string
}

func cmdGenerateBatchSummary(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "generate-batch-summary TODO",
		ShortDesc: "TODO",
		LongDesc: text.Doc(`
			TODO
		`),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &generateBatchSummary{}
		}),
	}
}

func (e *generateBatchSummary) RegisterFlags(p Param) {
	uc := e.baseCommandRun.RegisterFlags(p)
	e.presetsMixin.RegisterFlags(&e.Flags, uc)
	e.Flags.StringVar(&e.batch_id, "batch-id", "", text.Doc(`
		The batch to analyze.
	`))
}

func (e *generateBatchSummary) Run(ctx context.Context, a subcommands.Application, args []string) error {
	c, err := e.pinpointClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to create a Pinpoint client").Err()
	}

	p, err := e.getPreset(ctx)
	if err != nil {
		return errors.Annotate(err, "unable to load preset").Err()
	}
	if p.BatchSummaryReportSpec == nil {
		return fmt.Errorf("Preset must be a batch_summary_report_spec")
	}

	// Acquire all data for the batch
	req := &proto.ListJobsRequest{Filter: "batch_id=" + e.batch_id}
	resp, err := c.ListJobs(ctx, req)
	jobs := resp.Jobs
	if len(jobs) == 0 {
		return fmt.Errorf("No jobs were run for batch " + e.batch_id)
	}

	w := &waitForJobMixin{
		wait:  true,
		quiet: false,
	}
	dr := &downloadResultsMixin{
		downloadResults: false,
	}
	da := &downloadArtifactsMixin{
		downloadArtifacts: true,
	}
	err = waitAndDownloadJobList(&e.baseCommandRun,
		w, dr, da, ctx, a.GetOut(), c, jobs)

	/*
		var base_change, exp_change changeCfg

		// map[benchmark_name] -> list of <test_properties(story, cfg, etc.), experimentReport> pairs

		for _, job := range jobs {
			root_dir := job.
		}*/

	return nil
}
