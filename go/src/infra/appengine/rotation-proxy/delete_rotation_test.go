// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/clock/testclock"
	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/gae/service/datastore"
)

func TestDeleteRotations(t *testing.T) {
	t.Parallel()
	ctx := memory.Use(context.Background())
	cl := testclock.New(testclock.TestTimeUTC)
	currentTime := time.Unix(10000000, 0).UTC()
	cl.Set(currentTime)
	ctx = clock.Set(ctx, cl)

	Convey("delete old rotations", t, func() {
		// rotation1 has never been updated.
		rotation1 := &Rotation{
			Name: "rotation_1",
		}
		// rotation2 has been recently updated.
		rotation2 := &Rotation{
			Name:        "rotation_2",
			LastUpdated: currentTime.Add(-10 * time.Minute),
		}
		// rotation3 was last updated more than 7 days ago.
		rotation3 := &Rotation{
			Name:        "rotation_3",
			LastUpdated: currentTime.Add(-time.Hour * 24 * 8),
		}
		So(datastore.Put(ctx, []*Rotation{rotation1, rotation2, rotation3}), ShouldBeNil)
		datastore.GetTestable(ctx).CatchupIndexes()

		err := DeleteOldRotations(ctx)
		So(err, ShouldBeNil)

		// Uncomment when we enable real deletion.
		// q := datastore.NewQuery("Rotation")
		// rotations := []*Rotation{}
		// err = datastore.GetAll(ctx, q, &rotations)
		// So(err, ShouldBeNil)
		// So(len(rotations), ShouldEqual, 1)
		// So(rotations[0].Name, ShouldEqual, "rotation_2")
	})
}
