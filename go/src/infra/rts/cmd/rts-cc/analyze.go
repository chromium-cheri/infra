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
	testCaseJsonFile  string
}

func cmdAnalyze(authOpt *auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `analyze -rejections <path> -durations <path> -builder <name> [-testSuiteJsonFile <path>]`,
		ShortDesc: "Prints the expected recall and savings on the code coverage guided CQ run",
		LongDesc:  "Prints the expected recall and savings with the provided test suite json file/builder combination removed",
		CommandRun: func() subcommands.CommandRun {
			r := &analyzeCommandRun{authOpt: authOpt}
			r.Flags.StringVar(&r.builder, "builder", "", "Builder running the testSuite to exclude from tests")
			r.Flags.StringVar(&r.testSuite, "testSuite", "", "(For phase 2)A test suite name")
			r.Flags.StringVar(&r.testSuiteJsonFile, "testSuiteJsonFile", "", "(For phase 1)A json file containing file and a list of test suite name, such as {file_1: [test_suite_1]}")
			r.Flags.StringVar(&r.testCaseJsonFile, "testCaseJsonFile", "", "(For phase 2)A json file containing file and a list of test case ids, such as {file_1: [test_id_1]}")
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
	case r.testCaseJsonFile == "" && r.testSuiteJsonFile == "":
		return errors.New("-testCaseJsonFile or -testSuiteJsonFile is required")
	case r.testCaseJsonFile != "" && r.testSuite == "":
		return errors.New("-testSuiteJsonFile present, -testSuite is required")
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

	fileTestSuiteMapping := make(map[string][]string)
	fileTestCaseMapping := make(map[string][]string)
	var err error
	// Load the testing mapping from json file
	if r.testSuiteJsonFile != "" {
		fileTestSuiteMapping, err = loadFromJsonFile(r.testSuiteJsonFile)
		if err != nil {
			logging.Infof(ctx, err.Error())
			return 1
		}
	}

	if r.testCaseJsonFile != "" {
		fileTestCaseMappingTemp, err := loadFromJsonFile(r.testCaseJsonFile)
		if err != nil {
			logging.Infof(ctx, err.Error())
			return 1
		}
		// Fix some infra issues. the path all starts with //usr/local/google/code
		for key, values := range fileTestCaseMappingTemp {
			key = strings.Replace(key, "usr/local/google/code/", "", 1)
			fileTestCaseMapping[key] = values
			// fmt.Println(key)
		}
	}
	recommended_run_count := 0
	not_recommended_run_count := 0
	res, err := r.ev.Run(ctx, func(ctx context.Context, in eval.Input, out *eval.Output) error {
		if r.testSuiteJsonFile != "" {
			// Phase 1 evaluation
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
				if cc_recommended_test_suites[variantBuilderSuite] {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
					recommended_run_count += 1
				} else {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: math.Inf(1)}
					not_recommended_run_count += 1
				}
			}
		} else {
			// Phase 2 evaluation
			// Build cc_recommended_test_cases based on the fileTestCaseMapping and in.ChangedFiles.
			cc_recommended_test_cases := map[string]bool{}
			for _, file := range in.ChangedFiles {
				var filePath = file.Path
				// filePath = strings.TrimPrefix(filePath, "//")
				cases, ok := fileTestCaseMapping[filePath]
				// fmt.Println(filePath, cases)
				if ok {
					for _, c := range cases {
						prefix := "ninja://chrome/test:" + r.testSuite + "/"
						if !strings.Contains(c, prefix) {
							c = prefix + c
							// fmt.Println(c)
						}
						cc_recommended_test_cases[c] = true
					}
				}
			}
			// count := 0
			// for key, values := range cc_recommended_test_cases {
			// 	fmt.Println(key, values)
			// 	count += 1
			// 	if count >= 10 {
			// 		break
			// 	}
			// }

			for i, tv := range in.TestVariants {
				variantBuilderSuite := getBuilderSuiteString(tv.Variant)
				affectedBuilderSuite := r.builder + ":" + r.testSuite
				test_id := tv.Id
				// Note this strategy only works on affectedBuilderSuite.
				// If the variantBuilderSuite is not affectedBuilderSuite, keep that option via a 0 distance affectedness.
				// Otherwise, then use cc_recommended_test_cases to decide to run that suite or not.

				// fmt.Printf("evaluting variant %s \n", variantBuilderSuite)
				if !strings.Contains(variantBuilderSuite, affectedBuilderSuite) {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
					continue
				}
				// Use cc_recommended_test_suites to decide whether to remove it from eval.
				if cc_recommended_test_cases[test_id] {
					// fmt.Printf("Recommend %s, run\n", tv.Id)
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
					recommended_run_count += 1
				} else {
					// fmt.Printf("Not recommend %s, skip\n", tv.Id)
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: math.Inf(1)}
					not_recommended_run_count += 1
				}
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
	fmt.Printf("Recommended Test Case/Suite run count: %d\n", recommended_run_count)
	fmt.Printf("Not Recommended Test Case/Suite run count: %d\n", not_recommended_run_count)
	return 0
}

func loadFromJsonFile(fileName string) (map[string][]string, error) {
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

	// fmt.Println(lookup)
	// count := 0
	// for key, value := range lookup {
	// 	fmt.Println(key, value)
	// 	count += 1
	// 	if count >= 100 {
	// 		break
	// 	}
	// }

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
