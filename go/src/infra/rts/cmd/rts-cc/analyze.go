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
	"path/filepath"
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
	testSuiteJSONFile string
	testCaseJSONFile  string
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
			r.Flags.StringVar(&r.testSuiteJSONFile, "testSuiteJsonFile", "", "(For phase 1)A json file containing file and a list of test suite name, such as {file_1: [test_suite_1]}")
			r.Flags.StringVar(&r.testCaseJSONFile, "testCaseJsonFile", "", "(For phase 2)A json file containing file and a list of test case ids, such as {file_1: [test_id_1]}")
			r.ev.LogProgressInterval = 1000
			if err := r.ev.RegisterFlags(&r.Flags); err != nil {
				logging.Warningf(context.Background(), "RegisterFlags() return: %s", err.Error())
			}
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
	case r.testCaseJSONFile == "" && r.testSuiteJSONFile == "":
		return errors.New("-testCaseJsonFile or -testSuiteJsonFile is required")
	case r.testCaseJSONFile != "" && r.testSuite == "":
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
	// Only apply strategy when all files have the following extensions
	supportedExtensions := map[string]bool{
		".cc": true,
		".h":  true,
		".md": true,
	}
	var err error
	// Load the testing mapping from json file
	if r.testSuiteJSONFile != "" {
		fileTestSuiteMapping, err = loadFromJSONFile(r.testSuiteJSONFile)
		if err != nil {
			logging.Infof(ctx, err.Error())
			return 1
		}
	}

	if r.testCaseJSONFile != "" {
		fileTestCaseMappingTemp, err := loadFromJSONFile(r.testCaseJSONFile)
		if err != nil {
			logging.Infof(ctx, err.Error())
			return 1
		}
		// Fix some infra issues. the path all starts with //usr/local/google/code
		for key, values := range fileTestCaseMappingTemp {
			key = strings.Replace(key, "usr/local/google/code/", "", 1)
			fileTestCaseMapping[key] = values
		}
	}
	recommendedVariantCount := 0
	notRecommendedVariantCount := 0
	res, err := r.ev.Run(ctx, func(ctx context.Context, in eval.Input, out *eval.Output) error {
		if r.testSuiteJSONFile != "" {
			// Phase 1 evaluation
			// Build RecommendedTestSuites based on the fileTestSuiteMapping and in.ChangedFiles.
			RecommendedTestSuites := map[string]bool{}
			unsupportedExtensionPresented := false
			for _, file := range in.ChangedFiles {
				var fp = file.Path
				fp = strings.TrimPrefix(fp, "//")
				// fmt.Println("After TrimPrefix, it is: ", filePath)
				suites, ok := fileTestSuiteMapping[fp]
				if ok {
					for _, suite := range suites {
						RecommendedTestSuites[r.builder+":"+suite] = true
					}
				}
				ext := filepath.Ext(fp)
				_, ok = supportedExtensions[ext]
				if !ok {
					unsupportedExtensionPresented = true
					break
				}
			}
			for i, tv := range in.TestVariants {
				variantBuilderSuite := getBuilderSuiteString(tv.Variant)
				// Note this strategy only works on 'browser_tests' and 'interactive_ui_tests'.
				// If the variantBuilderSuite is neither of these, keep that option via a 0 distance affectedness.
				// Otherwise, then use RecommendedTestSuites to decide to run that suite or not.
				if unsupportedExtensionPresented {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
					recommendedVariantCount += 1
					continue
				}

				if !strings.Contains(variantBuilderSuite, r.builder) {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
					recommendedVariantCount += 1
					continue
				}
				// Set distance 0 for any suites that is not to be removed from eval.
				if !strings.Contains(variantBuilderSuite, ":browser_tests") &&
					!strings.Contains(variantBuilderSuite, ":interactive_ui_tests") {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
					recommendedVariantCount += 1
					continue
				}
				// Use RecommendedTestSuites to decide whether to remove it from eval.
				if RecommendedTestSuites[variantBuilderSuite] {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
					recommendedVariantCount += 1
				} else {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: math.Inf(1)}
					notRecommendedVariantCount += 1
				}
			}
		} else {
			// Phase 2 evaluation
			// Build RecommendedTestCases based on the fileTestCaseMapping and in.ChangedFiles.
			RecommendedTestCases := map[string]bool{}
			unsupportedExtensionPresented := false
			for _, file := range in.ChangedFiles {
				var fp = file.Path
				cases, ok := fileTestCaseMapping[fp]
				if ok {
					for _, c := range cases {
						prefix := "ninja://chrome/test:" + r.testSuite + "/"
						if !strings.Contains(c, prefix) {
							c = prefix + c
						}
						RecommendedTestCases[c] = true
					}
				}
				ext := filepath.Ext(fp)
				_, ok = supportedExtensions[ext]
				if !ok {
					unsupportedExtensionPresented = true
					break
				}
			}

			for i, tv := range in.TestVariants {
				variantBuilderSuite := getBuilderSuiteString(tv.Variant)
				affectedBuilderSuite := r.builder + ":" + r.testSuite
				testID := tv.Id
				// Note this strategy only works on affectedBuilderSuite.
				// If the variantBuilderSuite is not affectedBuilderSuite, keep that option via a 0 distance affectedness.
				// Otherwise, then use RecommendedTestCases to decide to run that suite or not.
				if unsupportedExtensionPresented {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
					recommendedVariantCount += 1
					continue
				}

				if !strings.Contains(variantBuilderSuite, affectedBuilderSuite) {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
					recommendedVariantCount += 1
					continue
				}
				// Use RecommendedTestCases to decide whether to remove it from eval.
				if RecommendedTestCases[testID] {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
					recommendedVariantCount += 1
				} else {
					out.TestVariantAffectedness[i] = rts.Affectedness{Distance: math.Inf(1)}
					notRecommendedVariantCount += 1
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
	if err := eval.PrintSpecificResults(res, os.Stdout, 0.0, true, false); err != nil {
		logging.Warningf(context.Background(), "PrintSpecificResults return %s", err.Error())
	}
	fmt.Printf("Recommended Test variant run count (baseline): %d\n", recommendedVariantCount)
	fmt.Printf("Not Recommended Test variant run count (saving): %d\n", notRecommendedVariantCount)
	return 0
}

func loadFromJSONFile(fileName string) (map[string][]string, error) {
	if fileName == "" {
		return nil, nil
	}
	f, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
		return nil, errors.New("failed to load the json file.")
	}
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("Close file err: %v", err)
		}
	}()

	fmt.Println("The File is opened successfully...")

	byteResult, _ := io.ReadAll(f)

	var lookup map[string][]string
	if err := json.Unmarshal([]byte(byteResult), &lookup); err != nil {
		return nil, err
	}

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
