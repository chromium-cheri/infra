// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testverdictingester

import (
	"context"
	"time"

	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/clock"
	rdbpbutil "go.chromium.org/luci/resultdb/pbutil"
	rdbpb "go.chromium.org/luci/resultdb/proto/v1"
	"go.chromium.org/luci/server/span"

	"infra/appengine/weetbix/internal/tasks/taskspb"
	"infra/appengine/weetbix/internal/testverdicts"
	"infra/appengine/weetbix/pbutil"
	"infra/appengine/weetbix/utils"
)

func recordIngestedInvocations(ctx context.Context, task *taskspb.IngestTestVerdicts, build *bbpb.Build, inv *rdbpb.Invocation) error {
	invID, err := rdbpbutil.ParseInvocationName(inv.Name)
	if err != nil {
		// This should never happen. Inv was originated from ResultDB.
		panic(err)
	}

	proj, subRealm := utils.SplitRealm(inv.Realm)
	contributedToCLSubmission := task.GetPresubmitRun().GetPresubmitRunSucceeded()
	hasUnsubmittedChanges := len(build.GetInput().GetGerritChanges()) != 0

	// Update the IngestedInvocations table.
	ingestedInv := &testverdicts.IngestedInvocation{
		Project:                      proj,
		IngestedInvocationID:         invID,
		SubRealm:                     subRealm,
		PartitionTime:                task.PartitionTime.AsTime(),
		HasUnsubmittedChanges:        hasUnsubmittedChanges,
		HasContributedToClSubmission: contributedToCLSubmission,
	}
	_, err = span.ReadWriteTransaction(ctx, func(ctx context.Context) error {
		ingestedInv.SaveUnverified(ctx)
		return nil
	})
	return err
}

// recordTestVerdicts records test verdicts from an test-verdict-ingestion task.
func recordTestVerdicts(ctx context.Context, task *taskspb.IngestTestVerdicts, build *bbpb.Build, inv *rdbpb.Invocation, tvs []*rdbpb.TestVariant) error {
	now := clock.Now(ctx)

	invId, err := rdbpbutil.ParseInvocationName(inv.Name)
	if err != nil {
		// This should never happen. Inv was originated from ResultDB.
		panic(err)
	}

	proj, subRealm := utils.SplitRealm(inv.Realm)
	contributedToCLSubmission := task.GetPresubmitRun().GetPresubmitRunSucceeded()
	hasUnsubmittedChanges := len(build.GetInput().GetGerritChanges()) != 0

	_, err = span.ReadWriteTransaction(ctx, func(ctx context.Context) error {
		for _, tv := range tvs {
			// Update the TestVerdicts table.
			expectedCount, unexpectedCount, skippedCount := countResults(tv)
			verdict := &testverdicts.TestVerdict{
				Project:                      proj,
				TestID:                       tv.TestId,
				PartitionTime:                task.PartitionTime.AsTime(),
				VariantHash:                  tv.VariantHash,
				IngestedInvocationID:         invId,
				SubRealm:                     subRealm,
				ExpectedCount:                expectedCount,
				UnexpectedCount:              unexpectedCount,
				SkippedCount:                 skippedCount,
				IsExonerated:                 tv.Status == rdbpb.TestVariantStatus_EXONERATED,
				PassedAvgDuration:            calcPassedAvgDuration(tv),
				HasUnsubmittedChanges:        hasUnsubmittedChanges,
				HasContributedToClSubmission: contributedToCLSubmission,
			}
			verdict.SaveUnverified(ctx)

			// Update the TestVariantRealms table.
			tvr := &testverdicts.TestVariantRealm{
				Project:           proj,
				TestID:            tv.TestId,
				VariantHash:       tv.VariantHash,
				SubRealm:          subRealm,
				Variant:           pbutil.VariantFromResultDB(tv.Variant),
				LastIngestionTime: now,
			}
			tvr.SaveUnverified(ctx)
		}
		return nil
	})
	return err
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

func calcPassedAvgDuration(tv *rdbpb.TestVariant) time.Duration {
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
		return 0
	}
	return totalDuration / time.Duration(count)
}
