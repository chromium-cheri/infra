// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package analyzedtestvariants

import (
	"context"

	"cloud.google.com/go/spanner"

	"go.chromium.org/luci/server/span"

	pb "infra/appengine/weetbix/proto/v1"
)

// Read reads AnalyzedTestVariant rows by keys.
func Read(ctx context.Context, ks spanner.KeySet, f func(*pb.AnalyzedTestVariant) error) (err error) {
	err = span.Read(ctx, "AnalyzedTestVariants", ks, []string{"Realm", "TestId", "VariantHash", "Status"}).Do(
		func(row *spanner.Row) (err error) {
			var status int64
			tv := &pb.AnalyzedTestVariant{}
			if err = row.Columns(&tv.Realm, &tv.TestId, &tv.VariantHash, &status); err != nil {
				return
			}
			tv.Status = pb.AnalyzedTestVariantStatus(status)
			return f(tv)
		},
	)
	return
}
