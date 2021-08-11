// Copyright 2021 The Chromium Authors.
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
	"infra/chromeperf/pinpoint"
	"infra/chromeperf/pinpoint/proto"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
)

type uploadRun struct {
	baseCommandRun
	downloadArtifactsMixin
	params      Param
	jobName     string
	check       bool
	bqTableName string
}

func (ar *uploadRun) RegisterFlags(p Param) {
	uc := ar.baseCommandRun.RegisterFlags(p)
	ar.downloadArtifactsMixin.RegisterFlags(&ar.Flags, uc)
	ar.Flags.BoolVar(&ar.check, "check", uc.CheckExperiment, text.Doc(`
		Return a non-zero exit status if there are statistically significant
		differences detected in the experiment.
	`))
	ar.Flags.StringVar(&ar.jobName, "job-name", "", text.Doc(`
		The job id to analyze.
	`))
	ar.Flags.StringVar(&ar.bqTableName, "table-name", "", text.Doc(`
		The bigquery table to write to.
	`))
}

func cmdWriteToBigQuery(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "write-to-biguery -job-name ... [-check]",
		ShortDesc: "writes the results of an experiment to bigquery",
		LongDesc: text.Doc(`
			// TODO
		`),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &uploadRun{}
		}),
	}
}

func (ar *uploadRun) Run(ctx context.Context, a subcommands.Application, args []string) error {
	c, err := ar.pinpointClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to create a Pinpoint client").Err()
	}

	h, err := ar.httpClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed creating an http client").Err()
	}

	j, err := c.GetJob(ctx, &proto.GetJobRequest{Name: pinpoint.LegacyJobName(ar.jobName)})
	if err != nil {
		return errors.Annotate(err, "failed getting job details").Err()
	}

	if err := ar.doDownloadArtifacts(ctx, a.GetOut(), h, ar.workDir, j); err != nil {
		return errors.Annotate(err, "failed downloading artifacts").Err()
	}
	return nil
}
