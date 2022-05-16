// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testverdictingester

import (
	"context"
	"fmt"
	"strings"
	"time"

	"cloud.google.com/go/spanner"
	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/sync/parallel"
	rdbpbutil "go.chromium.org/luci/resultdb/pbutil"
	rdbpb "go.chromium.org/luci/resultdb/proto/v1"
	"go.chromium.org/luci/server/span"

	"infra/appengine/weetbix/internal/ingestion/resultdb"
	"infra/appengine/weetbix/internal/tasks/taskspb"
	"infra/appengine/weetbix/internal/testresults"
	"infra/appengine/weetbix/pbutil"
	pb "infra/appengine/weetbix/proto/v1"
	"infra/appengine/weetbix/utils"
)

func extractIngestionOptions(task *taskspb.IngestTestVerdicts, build *bbpb.Build, inv *rdbpb.Invocation) (ingestionOptions, error) {
	invID, err := rdbpbutil.ParseInvocationName(inv.Name)
	if err != nil {
		// This should never happen. Inv was originated from ResultDB.
		panic(err)
	}

	proj, subRealm := utils.SplitRealm(inv.Realm)

	contributedToCLSubmission := false
	if task.PresubmitRun != nil {
		contributedToCLSubmission = task.PresubmitRun.PresubmitRunSucceeded
	}

	var buildStatus pb.BuildStatus
	switch build.Status {
	case bbpb.Status_CANCELED:
		buildStatus = pb.BuildStatus_BUILD_STATUS_CANCELED
	case bbpb.Status_SUCCESS:
		buildStatus = pb.BuildStatus_BUILD_STATUS_SUCCESS
	case bbpb.Status_FAILURE:
		buildStatus = pb.BuildStatus_BUILD_STATUS_FAILURE
	case bbpb.Status_INFRA_FAILURE:
		buildStatus = pb.BuildStatus_BUILD_STATUS_INFRA_FAILURE
	default:
		return ingestionOptions{}, fmt.Errorf("build has unknown status: %v", build.Status)
	}

	var changelist *testresults.Changelist
	gerritChanges := build.GetInput().GetGerritChanges()
	if len(gerritChanges) > 0 {
		change := gerritChanges[0]
		if !strings.HasSuffix(change.Host, "-review.googlesource.com") {
			return ingestionOptions{}, fmt.Errorf(`Gerrit host %q does not end in expected suffix "-review.googlesource.com"`, change.Host)
		}
		host := strings.TrimSuffix(change.Host, "-review.googlesource.com")
		changelist = &testresults.Changelist{
			Host:     host,
			Change:   change.Change,
			Patchset: change.Patchset,
		}
	}

	return ingestionOptions{
		Project:                      proj,
		SubRealm:                     subRealm,
		PartitionTime:                task.PartitionTime.AsTime(),
		InvocationID:                 invID,
		BuildStatus:                  buildStatus,
		HasContributedToClSubmission: contributedToCLSubmission,
		Changelist:                   changelist,
	}, nil
}

func recordIngestedInvocation(ctx context.Context, opts ingestionOptions) error {
	// Update the IngestedInvocations table.
	ingestedInv := &testresults.IngestedInvocation{
		Project:                      opts.Project,
		IngestedInvocationID:         opts.InvocationID,
		SubRealm:                     opts.SubRealm,
		PartitionTime:                opts.PartitionTime,
		BuildStatus:                  opts.BuildStatus,
		HasContributedToClSubmission: opts.HasContributedToClSubmission,
	}
	ingestedInv.Changelist = opts.Changelist

	_, err := span.ReadWriteTransaction(ctx, func(ctx context.Context) error {
		ingestedInv.SaveUnverified(ctx)
		return nil
	})
	return err
}

type ingestionOptions struct {
	Project                      string
	SubRealm                     string
	PartitionTime                time.Time
	InvocationID                 string
	BuildStatus                  pb.BuildStatus
	HasContributedToClSubmission bool
	Changelist                   *testresults.Changelist
}

type batch struct {
	testResults       []testresults.TestResult
	testVariantRealms []testresults.TestVariantRealm
}

func batchTestResults(opts ingestionOptions, inputC chan []*rdbpb.TestVariant, outputC chan batch) {
	const (
		batchSize = 1000
	)

	var trs []testresults.TestResult
	var tvrs []testresults.TestVariantRealm
	startBatch := func() {
		trs = make([]testresults.TestResult, 0, batchSize)
		tvrs = make([]testresults.TestVariantRealm, 0, batchSize)
	}
	outputBatch := func() {
		if len(trs) == 0 {
			// This should never happen.
			panic("Pushing empty batch")
		}
		writeBatch := batch{
			testResults:       trs,
			testVariantRealms: tvrs,
		}
		outputC <- writeBatch
	}

	startBatch()
	for tvs := range inputC {
		for _, tv := range tvs {
			// Limit batch size.
			// Keep all results for one test variant in one batch, so that the
			// TestVariantRealm record is kept together with the test results.
			if len(trs)+len(tv.Results) > batchSize {
				outputBatch()
				startBatch()
			}

			tvr := testresults.TestVariantRealm{
				Project:           opts.Project,
				TestID:            tv.TestId,
				VariantHash:       tv.VariantHash,
				SubRealm:          opts.SubRealm,
				Variant:           pbutil.VariantFromResultDB(tv.Variant),
				LastIngestionTime: spanner.CommitTimestamp,
			}
			tvrs = append(tvrs, tvr)

			exonerationStatus := resultdb.StatusFromExonerations(tv.Exonerations)

			// Group results into test runs and order them by start time.
			resultsByRun := resultdb.GroupAndOrderTestResults(tv.Results)
			for runIndex, run := range resultsByRun {
				for resultIndex, inputTR := range run {
					tr := testresults.TestResult{
						Project:                      opts.Project,
						TestID:                       tv.TestId,
						PartitionTime:                opts.PartitionTime,
						VariantHash:                  tv.VariantHash,
						IngestedInvocationID:         opts.InvocationID,
						RunIndex:                     int64(runIndex),
						ResultIndex:                  int64(resultIndex),
						IsUnexpected:                 !inputTR.Result.Expected,
						Status:                       resultdb.TestResultStatus(inputTR.Result.Status),
						ExonerationStatus:            exonerationStatus,
						SubRealm:                     opts.SubRealm,
						BuildStatus:                  opts.BuildStatus,
						HasContributedToClSubmission: opts.HasContributedToClSubmission,
					}
					if inputTR.Result.Duration != nil {
						d := new(time.Duration)
						*d = inputTR.Result.Duration.AsDuration()
						tr.RunDuration = d
					}
					if opts.Changelist != nil {
						// Copy the changelist to avoid any aliasing effects
						// from the caller changing the passed Changelist
						// object after we returned.
						tr.Changelist = new(testresults.Changelist)
						*tr.Changelist = *opts.Changelist
					}
					trs = append(trs, tr)
				}
			}
		}
	}
	if len(trs) > 0 {
		outputBatch()
	}
}

// recordTestResults records test results from an test-verdict-ingestion task.
func recordTestResults(ctx context.Context, opts ingestionOptions, inputC chan []*rdbpb.TestVariant) error { // task *taskspb.IngestTestVerdicts, build *bbpb.Build, inv *rdbpb.Invocation, tvsC chan []*rdbpb.TestVariant) error {
	const (
		workerCount = 8
		batchSize   = 1000
	)

	return parallel.WorkPool(workerCount, func(c chan<- func() error) {
		batchC := make(chan batch)

		// Split test variants into smaller batches so we have less than 20k
		// mutations in a single spanner transaction.
		c <- func() error {
			defer close(batchC)
			batchTestResults(opts, inputC, batchC)
			return nil
		}

		for batch := range batchC {
			// Bind to a local variable so it can be used in a goroutine without being
			// overwritten. See https://go.dev/doc/faq#closures_and_goroutines
			batch := batch

			c <- func() error {
				_, err := span.ReadWriteTransaction(ctx, func(ctx context.Context) error {
					for _, tvr := range batch.testVariantRealms {
						tvr.SaveUnverified(ctx)
					}
					for _, tr := range batch.testResults {
						tr.SaveUnverified(ctx)
					}
					return nil
				})
				return err
			}
		}
	})
}

func countResults(tv *rdbpb.TestVariant) (expected, unexpected, skipped int64) {
	for _, trb := range tv.Results {
		tr := trb.Result
		if tr.Status == rdbpb.TestStatus_SKIP {
			skipped++
		}
		if tr.Expected {
			expected++
		} else {
			unexpected++
		}
	}
	return
}

// calcPassedAvgDuration calculates the average duration of passed results.
// Return nil if there's no passed results.
func calcPassedAvgDuration(tv *rdbpb.TestVariant) *time.Duration {
	count := 0
	totalDuration := time.Duration(0)
	for _, trb := range tv.Results {
		tr := trb.Result
		if tr.Status != rdbpb.TestStatus_PASS {
			// Only calculate passed test results
			continue
		}
		count++
		totalDuration += tr.Duration.AsDuration()
	}
	if count == 0 {
		return nil
	}
	avgDuration := totalDuration / time.Duration(count)
	return &avgDuration
}
