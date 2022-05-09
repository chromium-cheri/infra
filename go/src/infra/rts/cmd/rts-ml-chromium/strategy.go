// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"math"
	"path"
	"regexp"
	"strings"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/api/gerrit"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/hardcoded/chromeinfra"

	"infra/rts"
	"infra/rts/filegraph/git"
	"infra/rts/internal/chromium"
	"infra/rts/presubmit/eval"
	evalpb "infra/rts/presubmit/eval/proto"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/storage"
)

// mustAlwaysRunTest returns true if the test file must never be skipped.
func mustAlwaysRunTest(testFile string) bool {
	switch {
	// Always run all third-party tests (never skip them),
	// except //third_party/blink which is actually first party.
	case strings.Contains(testFile, "/third_party/") && !strings.HasPrefix(testFile, "//third_party/blink/"):
		return true

	case testFile == "//third_party/blink/web_tests/wpt_internal/webgpu/cts.html":
		// Most of cts.html commits are auto-generated.
		// https://source.chromium.org/chromium/chromium/src/+/HEAD:third_party/blink/web_tests/wpt_internal/webgpu/cts.html;l=5;bpv=1;bpt=0
		// cts.html does not have meaningful edges in the file graph.
		return true

	default:
		return false
	}
}

var (
	// requireAllTests is a list of patterns of files that require running all
	// tests.
	requireAllTests = []string{
		// A CL changes the way tests run or their configurations.
		"//testing/.+",

		// The full list of modified files is not available, and the
		// graph does not include DEPSed file changes anyway.
		"//DEPS",

		// MB CLs change the way tests run or their configurations.
		"//tools/mb/.+",
	}
	requireAllTestsRegexp = regexp.MustCompile(fmt.Sprintf("^(%s)$", strings.Join(requireAllTests, "|")))

	disableRTS = errors.BoolTag{Key: errors.NewTagKey("skip RTS")}
)

// selectTests calls skipFile for test files that should be skipped.
// May return an error annotated with disableRTS tag and the message explaining
// why RTS was disabled.
func (r *selectRun) selectTests(skipFile func(*chromium.TestFile) error) (err error) {
	// Disable RTS if the number of files is unusual.
	if len(r.changedFiles) < chromium.MinChangedFiles || len(r.changedFiles) > chromium.MaxChangedFiles {
		return errors.Reason(
			"%d files were changed, which is outside of [%d, %d] range",
			len(r.changedFiles),
			chromium.MinChangedFiles,
			chromium.MaxChangedFiles,
		).Tag(disableRTS).Err()
	}

	// Check if any of the changed files requires all tests.
	if !r.ignoreExceptions {
		for f := range r.changedFiles {
			if requireAllTestsRegexp.MatchString(f) {
				return errors.Reason(
					"%q was changed, which matches regexp %s",
					f,
					requireAllTests,
				).Tag(disableRTS).Err()
			}
		}
	}
	r.strategy.Select(r.changedFiles.ToSlice(), func(fileName string) (keepGoing bool) {
		file, ok := r.testFiles[fileName]
		if !ok {
			return true
		}
		err = skipFile(file)
		return err == nil
	})
	return
}

// selectIndividualTests calls skipFile for individual tests that should be
// skipped additionally using the provided ML model to infer features.
// May return an error annotated with disableRTS tag and the message explaining
// why RTS was disabled.
func (r *selectRun) selectIndividualTests(ctx context.Context, skipTest func(string, string) error) (err error) {
	// Disable RTS if the number of files is unusual.
	if len(r.changedFiles) < chromium.MinChangedFiles || len(r.changedFiles) > chromium.MaxChangedFiles {
		return errors.Reason(
			"%d files were changed, which is outside of [%d, %d] range",
			len(r.changedFiles),
			chromium.MinChangedFiles,
			chromium.MaxChangedFiles,
		).Tag(disableRTS).Err()
	}

	// Check if any of the changed files requires all tests.
	if !r.ignoreExceptions {
		for f := range r.changedFiles {
			if requireAllTestsRegexp.MatchString(f) {
				return errors.Reason(
					"%q was changed, which matches regexp %s",
					f,
					requireAllTests,
				).Tag(disableRTS).Err()
			}
		}
	}

	// Collect the stability info for this run if we're apply the ML features
	authOpt := chromeinfra.DefaultAuthOptions()
	authOpt.Scopes = append(authOpt.Scopes, bigquery.Scope, gerrit.OAuthScope, storage.ScopeReadOnly)
	var bqClient *bigquery.Client
	if bqClient, err = chromium.NewBQClient(ctx, auth.NewAuthenticator(ctx, auth.InteractiveLogin, authOpt)); err != nil {
		return errors.Annotate(err, "failed to create BigQuery client").Err()
	}

	// TODO(sshrimp): Get the test to ml examples to effectively select
	logging.Warningf(ctx, "INCOMPLETE: %s", bqClient)
	fileToExamples, err := make(map[string][]mlExample), nil

	if err != nil {
		return err
	}

	r.strategy.EdgeReader = &git.EdgeReader{
		ChangeLogDistanceFactor:     1,
		FileStructureDistanceFactor: 0,
	}
	r.strategy.RunQuery(r.changedFiles.ToSlice(), func(fileName string, af rts.Affectedness) bool {
		if _, ok := fileToExamples[fileName]; ok {
			// Set the distances for all rows that use this file
			for i, row := range fileToExamples[fileName] {
				temp_row := row
				temp_row.UseGitDistance = true
				temp_row.GitDistance = af.Distance
				fileToExamples[fileName][i] = temp_row
			}
		}
		// This file too close to skip it.
		return true
	})

	r.strategy.EdgeReader = &git.EdgeReader{
		ChangeLogDistanceFactor:     0,
		FileStructureDistanceFactor: 1,
	}
	r.strategy.RunQuery(r.changedFiles.ToSlice(), func(fileName string, af rts.Affectedness) bool {
		if _, ok := fileToExamples[fileName]; ok {
			// Set the distances for all rows that use this file
			for i, row := range fileToExamples[fileName] {
				temp_row := row
				temp_row.UseFileDistance = true
				temp_row.FileDistance = af.Distance
				fileToExamples[fileName][i] = temp_row
			}
		}
		// This file too close to skip it.
		return true
	})

	var allRows []mlExample
	for _, fileRows := range fileToExamples {
		for _, example := range fileRows {
			allRows = append(allRows, example)
		}
	}

	predictions, err := fileInferMlModel(0, allRows, r.mlModelDir, r.cli)

	for i := range predictions {
		if predictions[i] > r.strategy.MaxDistance {
			err = skipTest(allRows[i].TestSuite, allRows[i].TestId)
			if err != nil {
				return err
			}
		}
	}
	return
}

func (r *createModelRun) evalStrategy(er *git.EdgeReader) eval.Strategy {
	onTestNotFound := func(ctx context.Context, tv *evalpb.TestVariant) {
		if strings.Contains(path.Base(tv.FileName), "autogen") {
			// This file is autogenerated.
			return
		}
		logging.Warningf(ctx, "test file not found: %s", tv.FileName)
	}
	gitStrategy := &git.SelectionStrategy{
		Graph: r.fg,
		EdgeReader: &git.EdgeReader{
			ChangeLogDistanceFactor:     1,
			FileStructureDistanceFactor: 0,
		},
		OnTestNotFound: onTestNotFound,
	}
	fileStrategy := &git.SelectionStrategy{
		Graph: r.fg,
		EdgeReader: &git.EdgeReader{
			ChangeLogDistanceFactor:     0,
			FileStructureDistanceFactor: 1,
		},
		OnTestNotFound: onTestNotFound,
	}

	return func(ctx context.Context, in eval.Input, out *eval.Output, threadId int) error {
		for _, f := range in.ChangedFiles {
			switch {
			case f.Repo != "https://chromium.googlesource.com/chromium/src":
				return errors.Reason("unexpected repo %q", f.Repo).Err()
			case requireAllTestsRegexp.MatchString(f.Path):
				return nil
			}
		}

		// Get the git based distance
		if err := gitStrategy.SelectEval(ctx, in, out); err != nil {
			return err
		}
		gitDistances := make([]float64, len(in.TestVariants))
		for i := 0; i < len(gitDistances); i++ {
			gitDistances[i] = out.TestVariantAffectedness[i].Distance
		}

		// Get the file based distance
		if err := fileStrategy.SelectEval(ctx, in, out); err != nil {
			return err
		}
		fileDistances := make([]float64, len(in.TestVariants))
		for i := 0; i < len(fileDistances); i++ {
			fileDistances[i] = out.TestVariantAffectedness[i].Distance
		}

		// Create the examples to be inferred, using the appropriate day
		var examples = make([]mlExample, len(in.TestVariants))
		for i := range in.TestVariants {

			if example, ok := r.stabilityMap[in.Timestamp][in.TestVariants[i].Id]; ok {
				example.GitDistance = gitDistances[i]
				example.UseGitDistance = gitDistances[i] != 0.0 && !math.IsInf(gitDistances[i], 0)
				example.FileDistance = fileDistances[i]
				example.UseFileDistance = fileDistances[i] != 0.0 && !math.IsInf(gitDistances[i], 0)
				examples[i] = example
			} else {
				example := mlExample{}
				example.GitDistance = gitDistances[i]
				example.UseGitDistance = gitDistances[i] != 0.0 && !math.IsInf(gitDistances[i], 0)
				example.FileDistance = fileDistances[i]
				example.UseFileDistance = fileDistances[i] != 0.0 && !math.IsInf(gitDistances[i], 0)
				examples[i] = example

				logging.Warningf(ctx, "Stability info not found: %s for %s", in.TestVariants[i].Id, in.Timestamp)
			}
		}

		predictions, err := fileInferMlModel(threadId, examples, r.mlModelDir, r.cli)
		if err != nil {
			return err
		}

		for i := range out.TestVariantAffectedness {
			out.TestVariantAffectedness[i] = rts.Affectedness{Distance: predictions[i]}
		}

		// No matter what filegraph said, never skip certain tests.
		for i, tv := range in.TestVariants {
			if mustAlwaysRunTest(tv.FileName) {
				out.TestVariantAffectedness[i] = rts.Affectedness{Distance: 0}
			}
		}
		return nil
	}
}
