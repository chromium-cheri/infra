// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strings"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/logging"

	"infra/rts"
	"infra/rts/presubmit/eval"
)

type analyzeCommandRun struct {
	subcommands.CommandRunBase
	authOpt           *auth.Options
	ev                eval.Eval
	builder           string
	testSuite         string
	testSuiteJsonFile string
}

func cmdAnalyze(authOpt *auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `analyze -rejections <path> -durations <path> -builder <name> [-testSuiteJsonFile <path>]`,
		ShortDesc: "Prints the expected recall and savings on the code coverage guided CQ run",
		LongDesc:  "Prints the expected recall and savings with the provided test suite json file/builder combination removed",
		CommandRun: func() subcommands.CommandRun {
			r := &analyzeCommandRun{authOpt: authOpt}
			r.Flags.StringVar(&r.builder, "builder", "", "Builder running the testSuite to exclude from tests")
			r.Flags.StringVar(&r.testSuiteJsonFile, "testSuiteJsonFile", "", "A json file containing file and a list of test suite name, such as {file_1: [test_suite_1]}")
			r.ev.LogProgressInterval = 1000
			r.ev.RegisterFlags(&r.Flags)
			return r
		},
	}
}

// Validate input command line flags.
func (r *analyzeCommandRun) validateFlags() error {
	if err := r.ev.ValidateFlags(); err != nil {
		return err
	}
	switch {
	case r.builder == "":
		return errors.New("-builder is required")
	default:
		return nil
	}
}

func (r *analyzeCommandRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, r, env)

	if err := r.validateFlags(); err != nil {
		logging.Infof(ctx, err.Error())
		return 1
	}

	// Load the testing mapping from json file
	fileTestSuiteMapping, err := loadTestSuiteJsonFile(r.testSuiteJsonFile)
	if err != nil {
		logging.Infof(ctx, err.Error())
		return 1
	}

	res, err := r.ev.Run(ctx, func(ctx context.Context, in eval.Input, out *eval.Output) error {
		// Build cc_recommended_test_suites based on the fileTestSuiteMapping and in.ChangedFiles.
		cc_recommended_test_suites := map[string]bool{}
		for _, file := range in.ChangedFiles {
			var filePath = file.Path
			filePath = strings.TrimPrefix(filePath, "//")
			// fmt.Println("After TrimPrefix, it is: ", filePath)
			suites, ok := fileTestSuiteMapping[filePath]
			if ok {
				for _, suite := range suites {
					cc_recommended_test_suites[r.builder+":"+suite] = true
				}
			}
		}
		// fmt.Println(cc_recommended_test_suites)
		for i, tv := range in.TestVariants {
			variantBuilderSuite := getBuilderSuiteString(tv.Variant)
			// Note this strategy only works on 'browser_tests' and 'interactive_ui_tests'.
			// If the variantBuilderSuite is neither of these, keep that option via a 0 distance affectedness.
			// Otherwise, then use cc_recommended_test_suites to decide to run that suite or not.

			// fmt.Printf("evaluting variant %s \n", variantBuilderSuite)
			if !strings.Contains(variantBuilderSuite, r.builder) {
				out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
				continue
			}
			// Set distance 0 for any suites that is not to be removed from eval.
			if !strings.Contains(variantBuilderSuite, ":browser_tests") &&
				!strings.Contains(variantBuilderSuite, ":interactive_ui_tests") {
				out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
				continue
			}
			// Use cc_recommended_test_suites to decide whether to remove it from eval.
			if r.testSuiteJsonFile != "" && cc_recommended_test_suites[variantBuilderSuite] == true {
				out.TestVariantAffectedness[i] = rts.Affectedness{Distance: math.Inf(1)}
			} else {
				out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
			}
		}

		return nil
	})

	if err != nil {
		logging.Infof(ctx, err.Error())
		return 1
	}

	// We don't care about the 100% recall and 0% savings threshold
	if len(res.Thresholds) > 1 {
		res.Thresholds = res.Thresholds[:1]
	}

	r.ev.LogAndClearFurthest(ctx)
	eval.PrintSpecificResults(res, os.Stdout, 0.0, false, false)
	return 0
}

func loadTestSuiteJsonFile(fileName string) (map[string][]string, error) {
	if fileName == "" {
		return nil, nil
	}
	f, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
		return nil, errors.New("failed to load the test suite json file.")
	}
	defer f.Close()

	fmt.Println("The File is opened successfully...")

	byteResult, _ := io.ReadAll(f)

	var lookup map[string][]string
	json.Unmarshal([]byte(byteResult), &lookup)

	fmt.Println(lookup)

	return lookup, nil
}

func getBuilderSuiteString(list []string) string {
	builder := ""
	testSuite := ""
	for _, b := range list {
		if strings.HasPrefix(b, "builder:") {
			builder = b[len("builder:"):]
		}
		if strings.HasPrefix(b, "test_suite:") {
			testSuite = b[len("test_suite:"):]
		}
	}
	if builder == "" || testSuite == "" {
		return ""
	}
	return builder + ":" + testSuite
}
