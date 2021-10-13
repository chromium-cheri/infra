// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testvariantupdator

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/protobuf/proto"

	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/server/span"
	"go.chromium.org/luci/server/tq"

	"infra/appengine/weetbix/internal/analyzedtestvariants"
	spanutil "infra/appengine/weetbix/internal/span"
	"infra/appengine/weetbix/internal/tasks/taskspb"
	"infra/appengine/weetbix/internal/verdicts"
	pb "infra/appengine/weetbix/proto/v1"
)

const (
	updateTestVariantTaskClass = "update-test-variant"
	updateTestVariantQueue     = "update-test-variant"
)

// RegisterTasksClass registers the task class for tq dispatcher.
func RegisterTasksClass() {
	tq.RegisterTaskClass(tq.TaskClass{
		ID:        updateTestVariantTaskClass,
		Prototype: &taskspb.UpdateTestVariant{},
		Queue:     updateTestVariantQueue,
		Kind:      tq.NonTransactional,
		Handler: func(ctx context.Context, payload proto.Message) error {
			task := payload.(*taskspb.UpdateTestVariant)
			schNext, err := updateTestVariant(ctx, task)
			if err != nil {
				return err
			}
			if schNext {
				// Need to schedule the next task for the test variant.
				tvKey := task.TestVariantKey
				return Schedule(ctx, tvKey.Realm, tvKey.TestId, tvKey.VariantHash)
			}
			return nil
		},
	})
}

// Schedule enqueues a task to update an AnalyzedTestVariant row.
func Schedule(ctx context.Context, realm, testID, variantHash string) error {
	return tq.AddTask(ctx, &tq.Task{
		Title: fmt.Sprintf("%s-%s-%s", realm, testID, variantHash),
		Payload: &taskspb.UpdateTestVariant{
			TestVariantKey: &taskspb.TestVariantKey{
				Realm:       realm,
				TestId:      testID,
				VariantHash: variantHash,
			},
		},
		Delay: time.Hour,
	})
}

func updateTestVariant(ctx context.Context, task *taskspb.UpdateTestVariant) (schNext bool, err error) {
	ctx, cancel := span.ReadOnlyTransaction(ctx)
	defer cancel()
	status, err := verdicts.ComputeTestVariantStatusFromVerdicts(ctx, task.TestVariantKey)
	if err != nil {
		return false, err
	}
	if err = updateTestVariantStatus(ctx, task.TestVariantKey, status); err != nil {
		return false, err
	}
	if status == pb.AnalyzedTestVariantStatus_CONSISTENTLY_EXPECTED || status == pb.AnalyzedTestVariantStatus_NO_NEW_RESULTS {
		// The test variant becomes uninteresting - it doesn't have now unexpected
		// failures. There won't be new results collected for it, hence no need to
		// schedule the next UpdateTestVariant task.
		return false, nil
	}
	return true, nil
}

// updateTestVariantStatus updates the Status and StatusUpdateTime of the
// AnalyzedTestVariants row if the provided status is different from the one
// in the row.
func updateTestVariantStatus(ctx context.Context, tvKey *taskspb.TestVariantKey, newStatus pb.AnalyzedTestVariantStatus) error {
	_, err := span.ReadWriteTransaction(ctx, func(ctx context.Context) error {
		// Get the old status.
		var oldStatus pb.AnalyzedTestVariantStatus
		err := analyzedtestvariants.Read(ctx, spanner.KeySets(spanner.Key{tvKey.Realm, tvKey.TestId, tvKey.VariantHash}), func(atv *pb.AnalyzedTestVariant) error {
			oldStatus = atv.Status
			return nil
		})
		if err != nil {
			return err
		}

		if oldStatus == newStatus {
			// Nothing to change.
			return nil
		}

		// Update Status and StatusUpdateTime.
		m := spanutil.UpdateMap("AnalyzedTestVariants", map[string]interface{}{
			"Realm":            tvKey.Realm,
			"TestId":           tvKey.TestId,
			"VariantHash":      tvKey.VariantHash,
			"Status":           int64(newStatus),
			"StatusUpdateTime": clock.Now(ctx),
		})
		span.BufferWrite(ctx, m)
		return nil
	})
	return err
}
