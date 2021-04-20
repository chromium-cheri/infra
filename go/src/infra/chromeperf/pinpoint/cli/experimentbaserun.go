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
	"encoding/json"
	"fmt"
	"infra/chromeperf/pinpoint"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/protobuf/encoding/prototext"
)

type experimentBaseRun struct {
	baseCommandRun
	waitForJobMixin
	downloadResultsMixin
	issue         bugValue
	configuration string

	// Git and Gerrit specific configuration flags for specifying CLs we're
	// running experiments with.
	gitilesHost, gerritHost, repository string

	// Commits and CLs for the base and experimental versions.
	baseCommit, expCommit string
	baseCL, expCL         clValue
}

// TODO(crbug.com/1174964): Move these parsers to luci/common/flags then migrate when done.

type bugValue struct {
	project string
	issueID int64
}

func (b *bugValue) String() string {
	return fmt.Sprintf("%s:%d", b.project, b.issueID)
}

var bugRe = regexp.MustCompile(`^([\w]+):([1-9][\d]*)$`)

func (b *bugValue) Set(i string) error {
	p := bugRe.FindStringSubmatch(i)
	if p == nil {
		return fmt.Errorf("bug id must match %s", bugRe)
	}
	b.project = p[1]
	issueID, err := strconv.ParseInt(p[2], 10, 64)
	if err != nil {
		return fmt.Errorf("bug id must fit in a 64-bit int")
	}
	b.issueID = issueID
	return nil
}

type clValue struct {
	clNum, patchSet int64
}

func (c *clValue) String() string {
	if c.patchSet == 0 {
		return fmt.Sprintf("%d", c.clNum)
	}
	return fmt.Sprintf("%d/%d", c.clNum, c.patchSet)
}

var clRe = regexp.MustCompile(`^([1-9][\d]*)(/([1-9][\d]*))?$`)

func (c *clValue) Set(i string) error {
	p := clRe.FindStringSubmatch(i)
	if p == nil {
		return fmt.Errorf("cl must match %s", clRe.String())
	}
	clNum, err := strconv.ParseInt(p[1], 10, 64)
	if err != nil {
		return fmt.Errorf("cl number must fit in 64 bits")
	}
	if len(p[3]) > 0 {
		patchSet, err := strconv.ParseInt(p[3], 10, 64)
		if err != nil {
			return fmt.Errorf("patchset must fit in 64 bits")
		}
		c.patchSet = patchSet
	}
	c.clNum = clNum
	return nil
}

func (e *experimentBaseRun) RegisterFlags(p Param) {
	e.baseCommandRun.RegisterFlags(p)
	e.waitForJobMixin.RegisterFlags(&e.Flags)
	e.downloadResultsMixin.RegisterFlags(&e.Flags)
	e.Flags.Var(&e.issue, "bug", text.Doc(`
		Monorail issue id in the form <project>:<issue id>.
	`))
	// TODO(crbug.com/1172875): Provide a command to query the list of supported configs.
	e.Flags.StringVar(&e.configuration, "cfg", "", text.Doc(`
		Configuration name supported by Pinpoint (AKA bot).
		`))
	e.Flags.StringVar(&e.baseCommit, "base-commit", "HEAD", text.Doc(`
		git commit hash (symbolic like HEAD, short-form, or long-form)
		for the base build.
	`))
	e.Flags.Var(&e.baseCL, "base-cl", text.Doc(`
		Gerrit CL to apply to base-commit (optional).
		This must be of the form <cl number>/<patchset number> or just <cl
		number>. When <patchset number> is not provided, we'll use the latest
		patchset of the CL.
	`))
	e.Flags.StringVar(&e.expCommit, "exp-commit", "HEAD", text.Doc(`
		git commit hash (symbolic like HEAD, short-form, or long-form)
		for the experiment build. This may be different from -base-commit
		and defaults to what -base-commit is set to.
	`))
	e.Flags.Var(&e.expCL, "exp-cl", text.Doc(`
		Gerrit CL to apply to exp-commit.
		This must be of the form <cl number>/<patchset number> or just <cl
		number>. When <patchset number> is not provided, we'll use the latest
		patchset of the CL.
	`))

	// We drop the error because we don't want to spam the user if they are
	// running from some random directory.
	gitilesHost, gerritHost, repository, _ := guessRepositoryDefaults(realGitCLIssue)

	e.Flags.StringVar(&e.gitilesHost, "gitiles-host", gitilesHost, text.Doc(`
      Gitiles host to retrieve commits from. This flag's default is inferred
      from the directory where the command is executed.
	`))
	e.Flags.StringVar(&e.gerritHost, "gerrit-host", gerritHost, text.Doc(`
      Gerrit host to retrieve CLs from. This flag's default is inferred from
      the directory where the command is executed.
	`))
	e.Flags.StringVar(&e.repository, "repository", repository, text.Doc(`
      Project associated with Gerrit and Gitiles to fetch code and CLs from.
      This flag's default is inferred from the directory where the command is
      executed.
	`))
}

const (
	defaultGitilesHost = "chromium.googlesource.com"
	defaultGerritHost  = "chromium-review.googlesource.com"
	defaultRepository  = "chromium/src"
)

func (e *experimentBaseRun) GetExperiment() pinpoint.Experiment {
	exp := pinpoint.Experiment{
		BaseCommit: &pinpoint.GitilesCommit{
			Host:    e.gitilesHost,
			Project: e.repository,
			GitHash: e.baseCommit,
		},
		ExperimentCommit: &pinpoint.GitilesCommit{
			Host:    e.gitilesHost,
			Project: e.repository,
			GitHash: e.expCommit,
		},
	}
	if e.baseCL.clNum > 0 {
		exp.BasePatch = &pinpoint.GerritChange{
			Host:     e.gerritHost,
			Project:  e.repository,
			Change:   e.baseCL.clNum,
			Patchset: e.baseCL.patchSet,
		}
	}
	if e.expCL.clNum > 0 {
		exp.ExperimentPatch = &pinpoint.GerritChange{
			Host:     e.gerritHost,
			Project:  e.repository,
			Change:   e.expCL.clNum,
			Patchset: e.expCL.patchSet,
		}
	}
	return exp
}

func newTelemetryBenchmark(benchmark, measurement, story string, storyTags, extraArgs []string) *pinpoint.TelemetryBenchmark {
	tb := &pinpoint.TelemetryBenchmark{
		Benchmark:   benchmark,
		Measurement: measurement,
	}
	if len(story) > 0 {
		tb.StorySelection = &pinpoint.TelemetryBenchmark_Story{
			Story: story,
		}
	}
	if len(storyTags) > 0 {
		tb.StorySelection = &pinpoint.TelemetryBenchmark_StoryTags{
			StoryTags: &pinpoint.TelemetryBenchmark_StoryTagList{
				StoryTags: storyTags,
			},
		}
	}
	tb.ExtraArgs = extraArgs
	return tb
}

func (e *experimentBaseRun) ExecuteTelemetryJob(ctx context.Context, a subcommands.Application, c pinpoint.PinpointClient, experiment pinpoint.Experiment, bot_cfg, benchmark, measurement, story string, storyTags, extraArgs []string) (error, string) {
	js := &pinpoint.JobSpec{
		ComparisonMode: pinpoint.JobSpec_PERFORMANCE,
		Config:         bot_cfg,

		// This is hard-coded for Chromium Telemetry.
		Target: "performance_test_suite",
		JobKind: &pinpoint.JobSpec_Experiment{
			Experiment: &experiment,
		},
		Arguments: &pinpoint.JobSpec_TelemetryBenchmark{
			TelemetryBenchmark: newTelemetryBenchmark(
				benchmark, measurement, story, storyTags, extraArgs),
		},
	}

	if e.issue.issueID != 0 {
		js.MonorailIssue = &pinpoint.MonorailIssue{
			Project: e.issue.project,
			IssueId: e.issue.issueID,
		}
	}
	j, err := c.ScheduleJob(ctx, &pinpoint.ScheduleJobRequest{Job: js})
	if err != nil {
		return errors.Annotate(err, "failed to ScheduleJob").Err(), ""
	}
	jobURL, err := legacyJobURL(j)
	var out string
	if err != nil {
		logging.Errorf(ctx, "ERROR: %s", err)
		out = prototext.Format(j)
	} else {
		out = jobURL
	}
	fmt.Fprintf(a.GetOut(), "Pinpoint job scheduled: %s\n", out)
	j, err = e.waitForJobMixin.waitForJob(ctx, c, j, a.GetOut())
	if err != nil {
		return err, out
	}
	return e.downloadResultsMixin.doDownloadResults(ctx, j), out
}

// guessRepositoryDefaults returns appropriate default values for a variety of
// flags. If no good default value can be inferred from the environment, or an
// error occurs, chromium-specific values will be returned along with any
// relevant error.
func guessRepositoryDefaults(writeJSON writeGitCLJSON) (gitilesHost, gerritHost, repository string, _ error) {
	var tmpName string
	{
		dir, err := ioutil.TempDir("", "pinpoint_git_cl")
		if err != nil {
			return defaultGitilesHost, defaultGerritHost, defaultRepository, err
		}
		defer os.RemoveAll(dir)
		tmpName = filepath.Join(dir, "issue.json")
	}

	if err := writeJSON(tmpName); err != nil {
		return defaultGitilesHost, defaultGerritHost, defaultRepository, err
	}
	bs, err := ioutil.ReadFile(tmpName)
	if err != nil {
		return defaultGitilesHost, defaultGerritHost, defaultRepository, err
	}
	var x struct {
		GerritHost    string `json:"gerrit_host"`
		GerritProject string `json:"gerrit_project"`
	}
	if err := json.Unmarshal(bs, &x); err != nil {
		return defaultGitilesHost, defaultGerritHost, defaultRepository, err
	}
	if x.GerritHost == "" || x.GerritProject == "" {
		return defaultGitilesHost, defaultGerritHost, defaultRepository, errors.Reason("no gerrit_host and/or gerrit_project found in `git cl issue` output: %s", bs).Err()
	}
	// Guess the gitiles host based off the gerrit host
	gitilesHost = strings.Replace(x.GerritHost, "-review", "", 1)
	return gitilesHost, x.GerritHost, x.GerritProject, nil
}

// writeGitCLJSON encapsulates the operation of executing `git cl issue` in a
// way that is easy to swap out for testing. Upon returning, the file at the
// provided path should be overwritten with the output JSON data.
//
// Use realGitCLIssue to actually execute the git command.
type writeGitCLJSON func(intoFile string) error

func realGitCLIssue(intoFile string) error {
	return exec.Command("git", "cl", "issue", "--json", intoFile).Run()
}
