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
	"slices"
	"strings"
	"sync"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/logging"

	"infra/rts"
	"infra/rts/presubmit/eval"
	evalpb "infra/rts/presubmit/eval/proto"
)

const (
	SUPPORTED_TEST_SUITE_1 = "browser_tests"
	SUPPORTED_TEST_SUITE_2 = "interactive_ui_tests"
)

type analyzeCommandRun struct {
	subcommands.CommandRunBase
	authOpt            *auth.Options
	ev                 eval.Eval
	osStr              string
	similarityJSONFile string
}

type debugEntry struct {
	filePath        string
	optimizedReason int
	testSuites      string
	testIds         string
}

func cmdAnalyze(authOpt *auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `analyze -rejections <path> -durations <path> -builder <name> [-testSuiteJsonFile <path>]`,
		ShortDesc: "Prints the expected recall and savings on the code coverage guided CQ run",
		LongDesc:  "Prints the expected recall and savings with the provided test suite json file/builder combination removed",
		CommandRun: func() subcommands.CommandRun {
			r := &analyzeCommandRun{authOpt: authOpt}
			r.Flags.StringVar(&r.osStr, "os", "", "(required)os sub string value such as Ubuntu for linux, Win for windows, Mac for MacOS, etc.")
			r.Flags.StringVar(&r.similarityJSONFile, "similarityJsonFile", "", "(optional)A json file containing similarity between test case ids, such as {test_id_1: [test_id_2, test_id_3]}")
			r.ev.LogProgressInterval = 1000
			if err := r.ev.RegisterFlags(&r.Flags); err != nil {
				logging.Warningf(context.Background(), "RegisterFlags() return: %s", err.Error())
			}
			return r
		},
	}
}

func logDebugEntry(ctx context.Context, m *sync.RWMutex, tv *evalpb.TestVariant, reason int, suite string, entries map[string][]debugEntry, changedFiles []*evalpb.SourceFile) {
	m.Lock()
	defer m.Unlock()
	d, ok := entries[tv.FileName]
	if !ok {
		d = make([]debugEntry, 0)
	}
	e := new(debugEntry)
	// Stop using tv.FileName as that is the test source file.
	files := []string{}
	for _, f := range changedFiles {
		files = append(files, f.Path)
	}
	slices.Sort(files)
	ck := strings.Join(files[:], ",")
	e.filePath = ck
	e.optimizedReason = reason
	e.testSuites = suite
	e.testIds = tv.Id
	entries[ck] = append(d, *e)
}

// Validate input command line flags.
func (r *analyzeCommandRun) validateFlags() error {
	if err := r.ev.ValidateFlags(); err != nil {
		return err
	}
	switch {
	case r.osStr == "":
		return errors.New("-os is required")
	case r.similarityJSONFile == "":
		return errors.New("-similarityJsonFile is required")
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

	fileDebuggingEntries := make(map[string][]debugEntry)
	testSimilarityMapping := make(map[string]map[string]bool)
	var mutex = &sync.RWMutex{}
	var err error

	// Read the test clustering from json file into testSimilarityMapping.
	// json file format {"test_id_1" : ["test_id_2", "test_id_3", ...]}
	if r.similarityJSONFile != "" {
		testSimilarityMappingTemp, err := loadFromJSONFile(r.similarityJSONFile)
		if err != nil {
			logging.Infof(ctx, err.Error())
			return 1
		}
		for key, values := range testSimilarityMappingTemp {
			if _, ok := testSimilarityMapping[key]; !ok {
				testSimilarityMapping[key] = map[string]bool{}
			}
			for _, value := range values {
				testSimilarityMapping[key][value] = true
			}
		}
	}
	// This is the list of test id to be dropped from rtz run.
	// The list is achieved via the testSimilarityMapping for any unpresent
	// test_id, then its similarity tests are added to testToBeTrimmed.
	var testToBeTrimmed sync.Map
	unchangedVariantCount := 0
	changedVariantCount := 0
	res, err := r.ev.Run(ctx, func(ctx context.Context, in eval.Input, out *eval.Output) error {
		optimizedReason := 0
		for i, tv := range in.TestVariants {
			variantBuilderSuite := getBuilderSuiteString(tv.Variant)
			osString := getOsString(tv.Variant)
			// Note this strategy only works on 'browser_tests' and 'interactive_ui_tests'.
			// If the variantBuilderSuite is neither of these, keep that option via a 0 distance affectedness.
			currentVariantBuilder := strings.Split(variantBuilderSuite, ":")[0]
			affectedBuilderSuite_1 := currentVariantBuilder + ":" + SUPPORTED_TEST_SUITE_1
			affectedBuilderSuite_2 := currentVariantBuilder + ":" + SUPPORTED_TEST_SUITE_2
			// Otherwise, then use RecommendedTestSuites to decide to run that suite or not.
			if !strings.Contains(osString, r.osStr) || (!strings.Contains(variantBuilderSuite, affectedBuilderSuite_1) && !strings.Contains(variantBuilderSuite, affectedBuilderSuite_2)) {
				// If osStr mismatch or neither of the builder suite name match, do nothing
				if !strings.Contains(osString, r.osStr) {
					optimizedReason = -1 // wrong osStr
				} else {
					optimizedReason = -2 // wrong test_suite name
				}
				out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
				unchangedVariantCount += 1
				logDebugEntry(ctx, mutex, tv, optimizedReason, variantBuilderSuite, fileDebuggingEntries, in.ChangedFiles)
				continue
			}
			if _, ok := testToBeTrimmed.Load(tv.Id); ok {
				out.TestVariantAffectedness[i] = rts.Affectedness{Distance: math.Inf(1)}
				continue
			}
			// Once a tv.Id is seen, add all its buddies from the same cluster to
			// testToBeTrimmed.
			if _, ok := testSimilarityMapping[tv.Id]; ok {
				for test_id := range testSimilarityMapping[tv.Id] {
					testToBeTrimmed.Store(test_id, true)
				}
			}
			out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
			unchangedVariantCount += 1
			logDebugEntry(ctx, mutex, tv, optimizedReason, variantBuilderSuite, fileDebuggingEntries, in.ChangedFiles)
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

	fmt.Printf("No behavior change Test variant run count (baseline): %d\n", unchangedVariantCount)
	fmt.Printf("Behavior change Test variant run count (saving): %d\n", changedVariantCount)
	debuggingFileList := []string{"sync_confirmation_handler.cc"}
	for _, f := range debuggingFileList {
		for k, v := range fileDebuggingEntries {
			if strings.Contains(k, f) {
				logging.Infof(ctx, "For file %s, %v", k, v)
			}
		}
	}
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
	// Returns a string such as "linux-rel:browser-tests"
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

func getOsString(list []string) string {
	// Returns a string such as "Ubuntu-22.04"
	osStr := ""
	for _, b := range list {
		if strings.HasPrefix(b, "os:") {
			osStr = b[len("os:"):]
		}
	}
	if osStr == "" {
		return ""
	}
	return osStr
}
