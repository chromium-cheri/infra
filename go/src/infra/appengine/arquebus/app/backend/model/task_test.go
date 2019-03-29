// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package model

import (
	"context"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/impl/memory"
	"go.chromium.org/gae/service/datastore"
)

var (
	taskIndex = &datastore.IndexDefinition{
		Kind:     "Task",
		Ancestor: true,
		SortBy: []datastore.IndexColumn{
			{Property: "Schedule", Descending: true},
		},
	}
)

func createSchedulesAndGetAll(c context.Context, aid string) []*Task {
	_, err := CreateSchedules(c, aid)
	So(err, ShouldBeNil)
	datastore.GetTestable(c).CatchupIndexes()

	_, tes, err := GetTasks(c, aid, nSchedules)
	return tes
}

func TestCreateSchedules(t *testing.T) {
	t.Parallel()

	Convey("CreateSchedules works", t, func() {
		c := memory.Use(context.Background())
		datastore.GetTestable(c).AddIndexes(taskIndex)

		// Create a test Assigner.
		aid := "test-assigner"
		aes := SaveAndGetAll(c, "rev-1", createConfig(aid))
		So(len(aes), ShouldEqual, 1)

		Convey("without existing tasks", func() {
			tes := createSchedulesAndGetAll(c, aid)
			So(len(tes), ShouldEqual, nSchedules)

			// The Task status should be Scheduled, and
			// the schedule should be after than now.
			now := time.Now().UTC()
			for _, te := range tes {
				So(te.Status, ShouldEqual, TaskStatus_Scheduled)
				So(te.Schedule.After(now), ShouldBeTrue)
			}
		})

		Convey("with 1 less tasks", func() {
			tes := createSchedulesAndGetAll(c, aid)
			So(len(tes), ShouldEqual, nSchedules)

			// Delete one
			deleted := tes[len(tes)-1]
			So(datastore.Delete(c, deleted), ShouldBeNil)
			datastore.GetTestable(c).CatchupIndexes()
			_, tes, err := GetTasks(c, aid, nSchedules)
			So(err, ShouldBeNil)
			So(len(tes), ShouldEqual, nSchedules-1)

			// Add it back
			tes = createSchedulesAndGetAll(c, aid)
			So(len(tes), ShouldEqual, nSchedules)
		})

		Convey("with 0 less tasks", func() {
			tes := createSchedulesAndGetAll(c, aid)
			So(len(tes), ShouldEqual, nSchedules)

			tes = createSchedulesAndGetAll(c, aid)
			So(len(tes), ShouldEqual, nSchedules)
		})
	})

	Convey("CreateSchedules skips drained assigners", t, func() {
		c := memory.Use(context.Background())
		datastore.GetTestable(c).AddIndexes(taskIndex)

		// Create a test Assigner.
		aid := "test-assigner"
		aes := SaveAndGetAll(c, "rev-1", createConfig(aid))
		So(len(aes), ShouldEqual, 1)

		// Drain it.
		aes[0].IsDrained = true
		So(datastore.Put(c, aes[0]), ShouldBeNil)

		tes, err := CreateSchedules(c, aid)
		So(err, ShouldBeNil)
		So(len(tes), ShouldEqual, 0)
	})
}
