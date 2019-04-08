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
	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/clock/testclock"
)

func TestUpdateAssigners(t *testing.T) {
	t.Parallel()

	Convey("UpdateAssigners", t, func() {
		c := memory.Use(context.Background())
		rev1, rev2, rev3 := "abc", "def", "ghi"

		// Ensure empty now.
		ds.GetTestable(c).CatchupIndexes()
		assigners, err := GetAllAssigners(c)
		So(err, ShouldBeNil)
		So(len(assigners), ShouldEqual, 0)

		Convey("Creates a new Assigner", func() {
			assigners := updateAndGetAllAssigners(
				c, rev1, createConfig("test-a"))
			So(len(assigners), ShouldEqual, 1)
			So(assigners[0].ID, ShouldEqual, "test-a")
		})

		Convey("Updates an existing Assigner", func() {
			assigners := updateAndGetAllAssigners(c, rev1, createConfig("test-a"))
			So(len(assigners), ShouldEqual, 1)
			So(assigners[0].ID, ShouldEqual, "test-a")

			// increase the interval just to check the Assigner
			// has been updated or not.
			cfg := createConfig("test-a")
			original := cfg.Interval.Seconds
			cfg.Interval.Seconds = original + 1
			changed := time.Duration(original+1) * time.Second

			Convey("With a new revision", func() {
				assigners := updateAndGetAllAssigners(c, rev2, cfg)
				So(len(assigners), ShouldEqual, 1)
				So(assigners[0].Interval, ShouldEqual, changed)
			})

			Convey("With the same new revision", func() {
				assigners := updateAndGetAllAssigners(c, rev1, cfg)
				So(len(assigners), ShouldEqual, 1)
				du := time.Duration(original) * time.Second
				So(assigners[0].Interval, ShouldEqual, du)
			})
		})

		Convey("Marks as removed if config removed", func() {
			// create
			id := "test-a"
			cfg := createConfig(id)
			assigners := updateAndGetAllAssigners(c, rev1, cfg)
			So(len(assigners), ShouldEqual, 1)
			So(assigners[0].ID, ShouldEqual, id)

			// remove
			assigners = updateAndGetAllAssigners(c, rev2)
			So(len(assigners), ShouldEqual, 0)

			// put it back
			assigners = updateAndGetAllAssigners(c, rev3, cfg)
			So(assigners[0].ID, ShouldEqual, id)
		})
	})
}

func TestEnsureScheduledTasks(t *testing.T) {
	t.Parallel()
	var err error

	Convey("EnsureScheduledTasks", t, func() {
		c := memory.Use(context.Background())
		cl := testclock.New(testclock.TestTimeUTC)
		c = clock.Set(c, cl)

		setupTaskIndexes(c)
		assigner := updateAndGetAllAssigners(c, "rev1", createConfig("a"))[0]
		So(assigner.IsDrained, ShouldEqual, false)

		// helpers to make the body of unit tests smaller.
		ensureScheduledTasks := func(c context.Context) []*Task {
			var tasks []*Task
			err = ds.RunInTransaction(c, func(c context.Context) error {
				tasks, err = EnsureScheduledTasks(c, assigner.ID)
				return err
			}, &ds.TransactionOptions{})
			So(err, ShouldBeNil)
			return tasks
		}
		getTasks := func(c context.Context, n int32) []*Task {
			tasks, err := GetTasks(c, assigner, n, false)
			So(err, ShouldBeNil)
			return tasks
		}

		Convey("with no tasks", func() {
			tasks := ensureScheduledTasks(c)
			So(len(tasks), ShouldEqual, 1)
		})

		Convey("with completed tasks only", func() {
			// create one and make it as completed.
			tasks := ensureScheduledTasks(c)
			So(len(tasks), ShouldEqual, 1)
			tasks[0].Status = TaskStatus_Succeeded
			So(ds.Put(c, tasks[0]), ShouldBeNil)

			// advance the current timestamp by the interval and run the
			// scheduler logic.
			cl.Add(assigner.Interval)
			ensureScheduledTasks(c)
			tasks = getTasks(c, 2)
			So(len(tasks), ShouldEqual, 2)
			So(tasks[0].Status, ShouldEqual, TaskStatus_Scheduled)
			So(tasks[0].ExpectedStart.Unix(), ShouldEqual, cl.Now().Add(assigner.Interval).Unix())
			So(tasks[1].Status, ShouldEqual, TaskStatus_Succeeded)
		})

		Convey("with a scheduled task", func() {
			tasks := ensureScheduledTasks(c)
			So(len(tasks), ShouldEqual, 1)
			cl.Add(time.Second)
			tasks = ensureScheduledTasks(c)
			So(len(tasks), ShouldEqual, 0)
			tasks = getTasks(c, 2)
			So(len(tasks), ShouldEqual, 1)
		})

		Convey("with a stale, scheduled task", func() {
			tasks := ensureScheduledTasks(c)
			So(len(tasks), ShouldEqual, 1)
			cl.Add(assigner.Interval)
			tasks = ensureScheduledTasks(c)
			So(len(tasks), ShouldEqual, 1)

			tasks = getTasks(c, 2)
			So(tasks[0].Status, ShouldEqual, TaskStatus_Scheduled)
			So(tasks[0].ExpectedStart.Unix(), ShouldEqual, cl.Now().Add(assigner.Interval).Unix())
		})

		Convey("with drained Assigner", func() {
			// Drain it.
			assigner.IsDrained = true
			So(ds.Put(c, assigner), ShouldBeNil)
			tasks := ensureScheduledTasks(c)
			So(len(tasks), ShouldEqual, 0)
		})
	})
}
