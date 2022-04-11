// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testverdictingester

import (
	"context"
	"time"

	"cloud.google.com/go/spanner"

	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/clock"
	rdbpbutil "go.chromium.org/luci/resultdb/pbutil"
	rdbpb "go.chromium.org/luci/resultdb/proto/v1"
	"go.chromium.org/luci/server/span"

	spanutil "infra/appengine/weetbix/internal/span"
	"infra/appengine/weetbix/internal/tasks/taskspb"
	"infra/appengine/weetbix/pbutil"
	pb "infra/appengine/weetbix/proto/v1"
	"infra/appengine/weetbix/utils"
)

// testVerdictEntry represents a row in the TestVerdicts table.
type testVerdictEntry struct {
	Project                      string
	TestID                       string
	PartitionTime                time.Time
	VariantHash                  string
	IngestedInvocationId         string
	SubRealm                     string
	ExpectedCount                int64
	UnexpectedCount              int64
	SkippedCount                 int64
	IsExonerated                 bool
	PassedAvgDurationUsec        int64
	HasUnsubmittedChanges        bool
	HasContributedToClSubmission bool
}

// testVariantRealmEntry represents a row in the TestVariantRealm table.
type testVariantRealmEntry struct {
	Project           string
	TestID            string
	VariantHash       string
	SubRealm          string
	Variant           *pb.Variant
	LastIngestionTime time.Time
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
	ms := make([]*spanner.Mutation, 0, 2*len(tvs)+1)

	// Update the IngestedInvocations table.
	row := map[string]interface{}{
		"Project":                      proj,
		"IngestedInvocationId":         invId,
		"SubRealm":                     subRealm,
		"PartitionTime":                task.PartitionTime,
		"HasUnsubmittedChanges":        hasUnsubmittedChanges,
		"HasContributedToClSubmission": contributedToCLSubmission,
	}
	ms = append(ms, spanner.InsertOrUpdateMap("IngestedInvocations", spanutil.ToSpannerMap(row)))

	// Update the TestVerdicts table and the TestVariantRealms table.
	for _, tv := range tvs {
		expectedCount, unexpectedCount, skippedCount := countResults(tv)
		row := map[string]interface{}{
			"Project":                      proj,
			"TestId":                       tv.TestId,
			"PartitionTime":                task.PartitionTime,
			"VariantHash":                  tv.VariantHash,
			"IngestedInvocationId":         invId,
			"SubRealm":                     subRealm,
			"ExpectedCount":                expectedCount,
			"UnexpectedCount":              unexpectedCount,
			"SkippedCount":                 skippedCount,
			"IsExonerated":                 tv.Status == rdbpb.TestVariantStatus_EXONERATED,
			"PassedAvgDurationUsec":        calcPassedAvgDuration(tv),
			"HasUnsubmittedChanges":        hasUnsubmittedChanges,
			"HasContributedToClSubmission": contributedToCLSubmission,
		}
		ms = append(ms, spanner.InsertOrUpdateMap("TestVerdicts", spanutil.ToSpannerMap(row)))

		row = map[string]interface{}{
			"Project":           proj,
			"TestId":            tv.TestId,
			"VariantHash":       tv.VariantHash,
			"SubRealm":          subRealm,
			"Variant":           pbutil.VariantFromResultDB(tv.Variant),
			"LastIngestionTime": now,
		}
		ms = append(ms, spanner.InsertOrUpdateMap("TestVariantRealms", spanutil.ToSpannerMap(row)))
	}

	_, err = span.ReadWriteTransaction(ctx, func(ctx context.Context) error {
		span.BufferWrite(ctx, ms...)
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

func calcPassedAvgDuration(tv *rdbpb.TestVariant) int64 {
	var count int64 = 0
	var totalDuration int64 = 0
	for _, trb := range tv.Results {
		tr := trb.Result
		if tr.Status != rdbpb.TestStatus_PASS {
			// Only calculate passed test results
			continue
		}
		count++
		totalDuration += tr.Duration.AsDuration().Microseconds()
	}
	if count == 0 {
		return 0
	}
	return totalDuration / count
}
