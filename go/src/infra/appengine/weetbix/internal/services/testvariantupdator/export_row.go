// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testvariantupdator

import (
	"context"

	"infra/appengine/weetbix/internal/config"
	"infra/appengine/weetbix/internal/services/testvariantbqexporter"
	"infra/appengine/weetbix/internal/tasks/taskspb"
	pb "infra/appengine/weetbix/proto/v1"
)

func shouldExport(bqExport config.BigQueryExport, oldStatus pb.AnalyzedTestVariantStatus) bool {
	switch {
	case bqExport == nil:
		return false
	case bqExport.Predicate == nil:
		// All test variants should be exported, oldStatus satisfies it.
		return true
	case bqExport.Status == pb.AnalyzedTestVariantStatus_STATUS_UNSPECIFIED:
		// Test variants with any status should be exported, oldStatus satisfies it.
		return true
	case bqExport.Status == oldStatus:
		return true
	default:
		return false
	}
}

func exportBQRowIfNeeded(ctx context.Context, tvKey taskspb.TestVariantKey, oldStatus pb.AnalyzedTestVariantStatus) error {
	rc, err := config.Realm(ctx, tvKey.Realm)
	if err != nil {
		return err
	}

	for _, bqExport := range rc.GetBqExports() {
		if !shouldExport(bqExport, oldStatus) {
			continue
		}
		bqtr := testvariantbqexporter.CreateBQExporter(
			&testvariantbqexporter.BigQueryExport{
				Realm: rc.
			},
		)
	}
}
