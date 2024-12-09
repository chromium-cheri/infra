// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"crypto/sha256"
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

type analyzeCommandRun struct {
	subcommands.CommandRunBase
	authOpt            *auth.Options
	ev                 eval.Eval
	builder            string
	osStr              string
	similarityJSONFile string
	debugMode          bool
}

type debugEntry struct {
	filePath        string
	optimizedReason int
	testSuites      string
	testIds         string
}

type variantEntry struct {
	lock       *sync.RWMutex
	candidates *sync.Map
}

func cmdAnalyze(authOpt *auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `analyze -rejections <path> -durations <path> -builder <name> [-testSuiteJsonFile <path>]`,
		ShortDesc: "Prints the expected recall and savings on the code coverage guided CQ run",
		LongDesc:  "Prints the expected recall and savings with the provided test suite json file/builder combination removed",
		CommandRun: func() subcommands.CommandRun {
			r := &analyzeCommandRun{authOpt: authOpt}
			r.Flags.StringVar(&r.builder, "builder", "", "(optional)Builder running the testSuite to exclude from tests")
			r.Flags.StringVar(&r.osStr, "os", "", "(optional)The os sub string value such as Ubuntu for linux, Win for windows, Mac for MacOS, etc.")
			r.Flags.StringVar(&r.similarityJSONFile, "similarity_json", "", "(required)A json file containing similarity between test case ids, such as {test_id_1: [test_id_2]}")
			r.Flags.BoolVar(&r.debugMode, "debug_mode", false, "(optional)A flag to indicate whether to have debug output.")
			r.ev.LogProgressInterval = 1000
			if err := r.ev.RegisterFlags(&r.Flags); err != nil {
				logging.Warningf(context.Background(), "RegisterFlags() return: %s", err.Error())
			}
			return r
		},
	}
}

func logDebugEntry(m *sync.RWMutex, tv *evalpb.TestVariant, reason int, suite string, entries map[string][]debugEntry, changedFiles []*evalpb.SourceFile) {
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
	// ck := strings.Join(files[:], ",")
	ck := signatureFromSourceFiles(changedFiles)
	e.filePath = strings.Join(files[:], ",")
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
	case r.similarityJSONFile == "":
		return errors.New("-similarity_json is required")
	default:
		return nil
	}
}

func addValuesToMap(data map[string]map[string]bool, key string, values []string) {
	if _, ok := data[key]; !ok {
		data[key] = map[string]bool{}
	}
	for _, value := range values {
		data[key][value] = true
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
	var mu = &sync.RWMutex{}
	var err error
	logging.Infof(ctx, "-builder=%s", r.builder)
	logging.Infof(ctx, "-similarity_json=%s", r.similarityJSONFile)
	if r.similarityJSONFile != "" {
		testSimilarityMappingTemp, err := loadFromJSONFile(r.similarityJSONFile)
		if err != nil {
			logging.Infof(ctx, err.Error())
			return 1
		}
		for key, values := range testSimilarityMappingTemp {
			addValuesToMap(testSimilarityMapping, key, values)
		}
	}
	// This is the list of test id to be dropped from rts run.
	// The list is achieved via the testSimilarityMapping for any unpresent
	// test_id, then its similarity tests are added to testToBeTrimmed.
	// Note this map requires synchronization protection
	// var testToBeTrimmed sync.Map
	variantHashTest := sync.Map{}
	unchangedVariantCount := 0
	changedVariantCount := 0
	res, err := r.ev.Run(ctx, func(ctx context.Context, in eval.Input, out *eval.Output) error {
		optimizedReason := -1

		for i, tv := range in.TestVariants {
			variantBuilderSuite := getBuilderSuiteString(tv.Variant)
			osString := getOsString(tv.Variant)
			affectedBuilder := r.builder
			inSignature := signatureFromSourceFiles(in.ChangedFiles)
			// Note this strategy only works on 'browser_tests' and 'interactive_ui_tests'.
			// If the variantBuilderSuite is neither of these, keep that option via a 0 distance affectedness.
			// Otherwise, then use RecommendedTestSuites to decide to run that suite or not.
			if !strings.Contains(variantBuilderSuite, affectedBuilder) || !strings.Contains(osString, r.osStr) {
				if !strings.Contains(variantBuilderSuite, affectedBuilder) {
					logging.Infof(ctx, "not including builder")
					optimizedReason = -3
				}
				if !strings.Contains(osString, r.osStr) {
					logging.Infof(ctx, "not including os string")
					optimizedReason = -4
				}
				out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
				unchangedVariantCount += 1
				logDebugEntry(mu, tv, optimizedReason, variantBuilderSuite, fileDebuggingEntries, in.ChangedFiles)
				continue
			}

			if _, ok := variantHashTest.Load(inSignature); !ok {
				// If this variant signature never saw before, reset testToBeTrimmed to give a round robin chance
				entry := variantEntry{}
				entry.candidates = &sync.Map{}
				entry.lock = &sync.RWMutex{}
				variantHashTest.Store(inSignature, entry)
			}
			testToBeTrimmedTemp, _ := variantHashTest.Load(inSignature)
			testToBeTrimmed := testToBeTrimmedTemp.(variantEntry)
			// If this test_id is already in testToBeTrimmed, skip this test run.
			testToBeTrimmed.lock.RLock()
			if _, ok := testToBeTrimmed.candidates.Load(tv.Id); ok {
				out.TestVariantAffectedness[i] = rts.Affectedness{Distance: math.Inf(1)}
				optimizedReason = 0
				logDebugEntry(mu, tv, optimizedReason, variantBuilderSuite, fileDebuggingEntries, in.ChangedFiles)
				testToBeTrimmed.lock.RUnlock()
				continue
			}
			testToBeTrimmed.lock.RUnlock()
			// If this test id has an entry in testSimilarityMapping, disallow its buddies.
			if _, ok := testSimilarityMapping[tv.Id]; ok {
				for test_id := range testSimilarityMapping[tv.Id] {
					testToBeTrimmed.lock.Lock()
					testToBeTrimmed.candidates.Store(test_id, true)
					testToBeTrimmed.lock.Unlock()
				}
			}
			out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
			unchangedVariantCount += 1
			logDebugEntry(mu, tv, optimizedReason, variantBuilderSuite, fileDebuggingEntries, in.ChangedFiles)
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
	if r.debugMode {
		for _, vs := range fileDebuggingEntries {
			for _, v := range vs {
				if v.optimizedReason == 0 {
					logging.Infof(ctx, "For file %s", v.filePath)
					logging.Infof(ctx, "OptimizedReason: %d", v.optimizedReason)
					logging.Infof(ctx, "Test Suite: %s", v.testSuites)
					logging.Infof(ctx, "TestId: %s", v.testIds)
					logging.Infof(ctx, "\n")
				}
			}
		}
		variantHashTest.Range(func(key, value any) bool {
			fmt.Println("Signature:", key, "Tests to remove:", value)
			return true // Continue iteration
		})
	}
	return 0
}

// Uses a list of path from sourceFiles to generate a variant hash.
func signatureFromSourceFiles(sourceFiles []*evalpb.SourceFile) string {
	// Returns the SHA256 hash sum of f.Path from given sourceFiles.
	var paths []string
	for _, f := range sourceFiles {
		paths = append(paths, f.Path)
	}
	concatenatedString := strings.Join(paths, "\n")
	hash := sha256.New()
	hash.Write([]byte(concatenatedString))
	sum := hash.Sum(nil)
	return fmt.Sprintf("%x", sum)
}

func loadFromJSONFile(fileName string) (map[string][]string, error) {
	// Loads and returns the json file from given path.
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
