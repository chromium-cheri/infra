// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metricscmd

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"

	"infra/build/siso/build"
	"infra/build/siso/ui"
)

const summaryUsage = `summarize siso_metrics.json

 $ siso metrics summary -C <dir> \
    [--step_types <types>] \
    [--elapsed_time_sorting] \
    [--elapsed-time=run|step] \
    [--input siso_metrics.json]

summarize <dir>/.siso_metrics.json (--input)
as depot_tools/post_ninja_build_summary.py does.
`

// summaryCmd returns the Command for the `metricssummary` subcommand provided by this package.
func summaryCmd() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "summary <args>...",
		ShortDesc: "summarize siso_metrics.json",
		LongDesc:  summaryUsage,
		CommandRun: func() subcommands.CommandRun {
			c := &summaryRun{}
			c.init()
			return c
		},
	}
}

type summaryRun struct {
	subcommands.CommandRunBase

	dir                string
	input              string
	stepTypes          string
	elapsedTime        string
	elapsedTimeSorting bool
}

func (c *summaryRun) init() {
	c.Flags.StringVar(&c.dir, "C", ".", "ninja running directory, where siso_metrics.json exists")
	c.Flags.StringVar(&c.input, "input", "siso_metrics.json", "filename of siso_metrics.json to summarize")
	c.Flags.StringVar(&c.stepTypes, "step_types", "", "semicolon separated glob patterns (go filepath.Match) for build-step grouping")
	c.Flags.StringVar(&c.elapsedTime, "elapsed_time", "run", `metrics to use for elapsed time. "run" or "step"`)
	c.Flags.BoolVar(&c.elapsedTimeSorting, "elapsed_time_sorting", false, "Sort output by elapsed time instead of weighted time")
}

func (c *summaryRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.run(ctx)
	if err != nil {
		switch {
		case errors.Is(err, flag.ErrHelp):
			fmt.Fprintf(os.Stderr, "%v\n%s\n", err, summaryUsage)
		default:
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		return 1
	}
	return 0
}

func (c *summaryRun) run(ctx context.Context) error {
	switch c.elapsedTime {
	case "run", "step":
	default:
		return fmt.Errorf(`wrong --elapsed_time=%s  "run" or "step". %w`, c.elapsedTime, flag.ErrHelp)
	}

	err := os.Chdir(c.dir)
	if err != nil {
		return err
	}
	metrics, err := loadMetrics(ctx, c.input)
	if err != nil {
		return err
	}

	if len(metrics) == 0 {
		return fmt.Errorf("no metrics data?")
	}

	// TODO(ukai): deduce wait time from the duration?

	var totalTime time.Duration
	var accumulatedDuration time.Duration
	var m []build.StepMetric
	for _, s := range metrics {
		if s.StepID == "" {
			// this is special entry for build metrics, not per step metrics.
			totalTime = time.Duration(s.Duration)
			continue
		}
		m = append(m, s)
		accumulatedDuration += c.elapsed(s)
	}
	metrics = m

	// Print the slowest build steps:
	fmt.Println("    Longest build steps:")
	if c.elapsedTimeSorting {
		sort.Slice(metrics, func(i, j int) bool {
			return c.elapsed(metrics[i]) > c.elapsed(metrics[j])
		})
	} else {
		sort.Slice(metrics, func(i, j int) bool {
			return metrics[i].WeightedDuration > metrics[j].WeightedDuration
		})
	}
	longCount := 10
	m = metrics
	if len(m) > longCount {
		m = m[:longCount]
	}
	for _, s := range m {
		fmt.Printf("      %8s weighted to build %s (%s elapsed time)\n",
			ui.FormatDuration(time.Duration(s.WeightedDuration)),
			relPath(c.dir, s.Output),
			ui.FormatDuration(c.elapsed(s)))
	}

	// Sum up the time by file extension/type of the output file
	am, err := c.aggregate(metrics)
	if err != nil {
		return err
	}
	fmt.Println("    Time by build-step type:")
	if c.elapsedTimeSorting {
		sort.Slice(am, func(i, j int) bool {
			return am[i].Duration > am[j].Duration
		})
	} else {
		sort.Slice(am, func(i, j int) bool {
			return am[i].WeightedDuration > am[j].WeightedDuration
		})
	}
	// Print the slowest build target types:
	longCount += len(strings.Split(c.stepTypes, ";"))
	if len(am) > longCount {
		am = am[:longCount]
	}
	for _, s := range am {
		fmt.Printf("      %8s weighted to generate %d %s files (%s elapsed time sum)\n",
			ui.FormatDuration(s.WeightedDuration),
			s.Count,
			s.Type,
			ui.FormatDuration(s.Duration))
	}
	if totalTime == 0 {
		return nil
	}
	fmt.Printf("    %s weighted time (%s elapsed time sum, %1.1fx parallelism)\n",
		ui.FormatDuration(totalTime),
		ui.FormatDuration(accumulatedDuration),
		accumulatedDuration.Seconds()/totalTime.Seconds())
	fmt.Printf("    %d build steps completed, average of %1.2f/s\n",
		len(metrics),
		float64(len(metrics))/totalTime.Seconds())
	return nil
}

type aggregatedMetric struct {
	Type             string
	Count            int
	Duration         time.Duration
	WeightedDuration time.Duration
}

func (c *summaryRun) aggregate(metrics []build.StepMetric) ([]aggregatedMetric, error) {
	pats := strings.Split(c.stepTypes, ";")
	am := make(map[string]aggregatedMetric)
	for _, m := range metrics {
		if m.StepID == "" {
			continue
		}
		t, err := stepType(m, pats)
		if err != nil {
			return nil, err
		}
		a := am[t]
		a.Type = t
		a.Count++
		a.Duration += c.elapsed(m)
		a.WeightedDuration += time.Duration(m.WeightedDuration)
		am[t] = a
	}
	var ret []aggregatedMetric
	for _, v := range am {
		ret = append(ret, v)
	}
	return ret, nil
}

func (c *summaryRun) elapsed(m build.StepMetric) time.Duration {
	switch c.elapsedTime {
	case "run":
		return time.Duration(m.RunTime)
	case "step":
	}
	return time.Duration(m.Duration)
}

func relPath(base, fname string) string {
	r, err := filepath.Rel(base, fname)
	if err != nil {
		return fname
	}
	return r
}

func stepType(metric build.StepMetric, pats []string) (string, error) {
	for _, p := range pats {
		ok, err := filepath.Match(p, metric.Output)
		if err != nil {
			return "", err
		}
		if ok {
			return p, nil
		}
	}
	return filepath.Ext(metric.Output), nil
}
