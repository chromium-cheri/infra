// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bugclusters

import (
	"context"
	"testing"

	"cloud.google.com/go/spanner"
	"go.chromium.org/luci/server/span"

	"infra/appengine/weetbix/internal/testutil"

	. "github.com/smartystreets/goconvey/convey"
)

// setBugClusters replaces the set of stored bug clusters to match the given set.
func setBugClusters(ctx context.Context, bcs []*BugCluster) {
	testutil.MustApply(ctx,
		spanner.Delete("BugClusters", spanner.AllKeys()))
	// Insert some BugClusters.
	_, err := span.ReadWriteTransaction(ctx, func(ctx context.Context) error {
		for _, bc := range bcs {
			if err := Create(ctx, bc); err != nil {
				return err
			}
		}
		return nil
	})
	So(err, ShouldBeNil)
}

func TestRead(t *testing.T) {
	ctx := testutil.SpannerTestContext(t)
	Convey(`Read`, t, func() {

		Convey(`Empty`, func() {
			setBugClusters(ctx, nil)

			clusters, err := ReadActive(span.Single(ctx))
			So(err, ShouldBeNil)
			So(clusters, ShouldBeNil)
		})

		Convey(`Multiple`, func() {
			clustersToCreate := []*BugCluster{
				{
					Project:             "project1",
					Bug:                 "monorail/project/1",
					AssociatedClusterID: "some-cluster-id1",
					IsActive:            true,
				},
				{
					Project:             "project2",
					Bug:                 "monorail/project/2",
					AssociatedClusterID: "some-cluster-id2",
					IsActive:            false,
				},
				{
					Project:             "project3",
					Bug:                 "monorail/project/3",
					AssociatedClusterID: "some-cluster-id3",
					IsActive:            true,
				},
			}
			setBugClusters(ctx, clustersToCreate)

			clusters, err := ReadActive(span.Single(ctx))
			So(err, ShouldBeNil)
			So(clusters, ShouldResemble, []*BugCluster{
				{
					Project:             "project1",
					Bug:                 "monorail/project/1",
					AssociatedClusterID: "some-cluster-id1",
					IsActive:            true,
				},
				{
					Project:             "project3",
					Bug:                 "monorail/project/3",
					AssociatedClusterID: "some-cluster-id3",
					IsActive:            true,
				},
			})
		})
	})
}
