// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package metricscmp is metricscmp subcommand to compare siso_metrics.json.
package metricscmp

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"infra/build/siso/build"
	"infra/build/siso/flags"
)

const usage = `compare siso_metrics.json.

 $ siso metricscmp -C <dir> [--format <format>] \
   [--input_a siso_metrics.json] \
   [--input_b siso_metrics.json.0]

compares <dir>/siso_metrics.json (--input_a) and
<dir>/siso_metrics.json.0 (--input_b).

output format can be "diff" or "join".

diff shows duration difference: input_a - input_b
 to see difference for each duration per outputs,
 so what outputs became slower or what step of the outputs became slower
 than before.
join makes a pair of metrics for each output.
 to see difference per outputs,
 e.g. check cmdhash, action has been changed etc.

default output is diff.
`

var formats = map[string]func([]build.StepMetric) error{
	"diff": outputDiff,
	"join": outputJoin,
}

var formatKeys = func() []string {
	var keys []string
	for k := range formats {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}()

func Run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("metricscmp", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "%s\n", usage)
		fs.PrintDefaults()
	}
	var inputA, inputB, format string
	fs.StringVar(&inputA, "input_a", "siso_metrics.json", "target siso_metrics.json")
	fs.StringVar(&inputB, "input_b", "siso_metrics.json.0", "base siso_metrics.json")
	fs.StringVar(&format, "format", "diff", fmt.Sprintf("output format: %q", formatKeys))
	err := fs.Parse(args)
	if err != nil {
		return err
	}
	if len(args) != 0 {
		fs.Usage()
		return fmt.Errorf("arguments provided but not expected")
	}

	output, ok := formats[format]
	if !ok {
		return fmt.Errorf("unknown format %q: known formats %q: %w", format, formatKeys, flag.ErrHelp)
	}

	x, err := loadMetrics(ctx, filepath.Join(flags.WorkDir, inputA))
	if err != nil {
		return err
	}
	y, err := loadMetrics(ctx, filepath.Join(flags.WorkDir, inputB))
	if err != nil {
		return err
	}
	z := join(x, y)
	for _, m := range z {
		err := output(m)
		if err != nil {
			return err
		}
	}
	return nil
}

func outputJoin(m []build.StepMetric) error {
	buf, err := json.Marshal(m)
	if err != nil {
		return err
	}
	fmt.Printf("%s\n", buf)
	return nil
}

func outputDiff(m []build.StepMetric) error {
	d := struct {
		Action string `json:"action"`
		Rule   string `json:"rule,omitempty"`
		Output string `json:"output"`

		Ready            build.IntervalMetric `json:"ready"`
		Start            build.IntervalMetric `json:"start"`
		Duration         build.IntervalMetric `json:"duration"`
		WeightedDuration build.IntervalMetric `json:"weighted_duration"`
		RunTime          build.IntervalMetric `json:"run"`
		QueueTime        build.IntervalMetric `json:"queue"`
		ExecTime         build.IntervalMetric `json:"exec"`
	}{
		Action:           m[0].Action,
		Output:           m[0].Output,
		Ready:            m[0].Ready - m[1].Ready,
		Start:            m[0].Start - m[1].Start,
		Duration:         m[0].Duration - m[1].Duration,
		WeightedDuration: m[0].WeightedDuration - m[1].WeightedDuration,
		RunTime:          m[0].RunTime - m[1].RunTime,
		QueueTime:        m[0].QueueTime - m[1].QueueTime,
		ExecTime:         m[0].ExecTime - m[1].ExecTime,
	}
	buf, err := json.Marshal(d)
	if err != nil {
		return err
	}
	fmt.Printf("%s\n", buf)
	return nil
}

func loadMetrics(ctx context.Context, fname string) ([]build.StepMetric, error) {
	f, err := os.Open(fname)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	d := json.NewDecoder(f)
	var metrics []build.StepMetric
	for {
		var m build.StepMetric
		err := d.Decode(&m)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse error in %s:%d: %w", fname, d.InputOffset(), err)
		}
		metrics = append(metrics, m)
	}
	return metrics, nil
}

func join(x, y []build.StepMetric) [][]build.StepMetric {
	xm := indexMap(x)
	ym := indexMap(y)

	km := map[string]bool{}
	var keys []string
	for k := range xm {
		keys = append(keys, k)
		km[k] = true
	}
	for k := range ym {
		if km[k] {
			continue
		}
		keys = append(keys, k)
		km[k] = true
	}
	sort.Strings(keys)
	var r [][]build.StepMetric
	for _, k := range keys {
		r = append(r, []build.StepMetric{xm[k], ym[k]})
	}
	return r
}

func indexMap(x []build.StepMetric) map[string]build.StepMetric {
	r := make(map[string]build.StepMetric)
	for _, m := range x {
		output := m.Output
		r[output] = m
	}
	return r
}
