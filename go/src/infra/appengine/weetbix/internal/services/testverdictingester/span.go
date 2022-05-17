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
	"github.com/pkg/errors"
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

type ingestionOptions struct {
	Project                      string
	SubRealm                     string
	PartitionTime                time.Time
	InvocationID                 string
	BuildStatus                  pb.BuildStatus
	HasContributedToClSubmission bool
	Changelists                  []testresults.Changelist
	PresubmitRun                 *testresults.PresubmitRun
}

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

	gerritChanges := build.GetInput().GetGerritChanges()
	changelists := make([]testresults.Changelist, 0, len(gerritChanges))
	for _, change := range gerritChanges {
		if !strings.HasSuffix(change.Host, "-review.googlesource.com") {
			return ingestionOptions{}, fmt.Errorf(`gerrit host %q does not end in expected suffix "-review.googlesource.com"`, change.Host)
		}
		host := strings.TrimSuffix(change.Host, "-review.googlesource.com")
		changelists = append(changelists, testresults.Changelist{
			Host:     host,
			Change:   change.Change,
			Patchset: change.Patchset,
		})
	}

	var presubmitRun *testresults.PresubmitRun
	if task.PresubmitRun != nil {
		presubmitRun = &testresults.PresubmitRun{
			Mode:  task.PresubmitRun.Mode,
			Owner: task.PresubmitRun.Owner,
		}
	}

	return ingestionOptions{
		Project:                      proj,
		SubRealm:                     subRealm,
		PartitionTime:                task.PartitionTime.AsTime(),
		InvocationID:                 invID,
		BuildStatus:                  buildStatus,
		HasContributedToClSubmission: contributedToCLSubmission,
		Changelists:                  changelists,
		PresubmitRun:                 presubmitRun,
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
		Changelists:                  opts.Changelists,
		PresubmitRun:                 opts.PresubmitRun,
	}
	m := ingestedInv.SaveUnverified()

	_, err := span.ReadWriteTransaction(ctx, func(ctx context.Context) error {
		span.BufferWrite(ctx, m)
		return nil
	})
	return err
}

type batch struct {
	mutations []*spanner.Mutation
}

func batchTestResults(opts ingestionOptions, inputC chan []*rdbpb.TestVariant, outputC chan batch) {
	const (
		batchSize = 1000
	)

	// The number of test results in the current batch.
	var trCount int
	var ms []*spanner.Mutation
	startBatch := func() {
		ms = make([]*spanner.Mutation, 0, 2*batchSize)
		trCount = 0
	}
	outputBatch := func() {
		if len(ms) == 0 {
			// This should never happen.
			panic("Pushing empty batch")
		}
		writeBatch := batch{
			mutations: ms,
		}
		outputC <- writeBatch
	}

	startBatch()
	for tvs := range inputC {
		for _, tv := range tvs {
			// Limit batch size.
			// Keep all results for one test variant in one batch, so that the
			// TestVariantRealm record is kept together with the test results.
			if trCount+len(tv.Results) > batchSize {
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
			ms = append(ms, tvr.SaveUnverified())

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
						Changelists:                  opts.Changelists,
						PresubmitRun:                 opts.PresubmitRun,
					}
					if inputTR.Result.Duration != nil {
						d := new(time.Duration)
						*d = inputTR.Result.Duration.AsDuration()
						tr.RunDuration = d
					}
					// Convert the test result into a mutation immediately
					// to avoid storing both the TestResult object and
					// mutation object in memory until the transaction
					// commits.
					ms = append(ms, tr.SaveUnverified())
					trCount++
				}
			}
		}
	}
	if len(ms) > 0 {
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
					span.BufferWrite(ctx, batch.mutations...)
					return nil
				})
				return errors.Wrap(err, "insert test results and test variant realms")
			}
		}
	})
}
