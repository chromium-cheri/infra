// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package reconciler

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"infra/qscheduler/qslib/scheduler"

	"github.com/kylelemons/godebug/pretty"

	. "github.com/smartystreets/goconvey/convey"

	"go.chromium.org/luci/common/data/stringset"
)

func assertAssignments(t *testing.T, description string,
	got []Assignment, want []Assignment) {
	t.Helper()
	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf(fmt.Sprintf("%s got unexpected assignment diff (-got +want): %s", description, diff))
	}
}

// TestOneAssignment tests that a scheduler assignment for a single idle
// worker is correctly assigned, and that subsequent calls after Notify
// return the correct results.
func TestOneAssignment(t *testing.T) {
	Convey("Given an empty scheduler and reconciler state", t, func() {
		ctx := context.Background()
		t0 := time.Unix(0, 0)
		t1 := time.Unix(1, 0)
		t2 := time.Unix(2, 0)
		s := scheduler.New(t0)
		r := New()

		Convey("given an idle task has been notified", func() {
			aid := scheduler.AccountID("Account1")
			labels := stringset.NewFromSlice("Label1")
			rid := scheduler.RequestID("Request1")
			taskUpdate := &TaskWaitingRequest{
				AccountID:           aid,
				ProvisionableLabels: labels,
				RequestID:           rid,
				Time:                t0,
				EnqueueTime:         t0,
			}

			r.NotifyTaskWaiting(ctx, s, scheduler.NullEventSink, taskUpdate)

			Convey("when AssignTasks is called for a worker that has the task's provisionable label", func() {
				wid := scheduler.WorkerID("Worker1")
				as := r.AssignTasks(ctx, s, t0, scheduler.NullEventSink, &IdleWorker{ID: wid, Labels: labels})

				Convey("then it is given the assigned task with no provision required.", func() {
					So(as, ShouldHaveLength, 1)
					a := as[0]
					So(a.RequestID, ShouldEqual, rid)
					So(a.WorkerID, ShouldEqual, wid)
					So(a.ProvisionRequired, ShouldBeFalse)
				})
			})

			Convey("when AssignTasks is called for a worker that doesn't have task's provisionable label", func() {
				wid := scheduler.WorkerID("Worker1")
				as := r.AssignTasks(ctx, s, t0, scheduler.NullEventSink, &IdleWorker{ID: wid})

				Convey("then it is given the assigned task with provision required.", func() {
					So(as, ShouldHaveLength, 1)
					a := as[0]
					So(a.RequestID, ShouldEqual, rid)
					So(a.WorkerID, ShouldEqual, wid)
					So(a.ProvisionRequired, ShouldBeTrue)
				})

				Convey("when AssignTasks is called again for the same worker", func() {
					as = r.AssignTasks(ctx, s, t1, scheduler.NullEventSink, &IdleWorker{ID: wid})
					Convey("then it is given the same task.", func() {
						So(as, ShouldHaveLength, 1)
						a := as[0]
						So(a.RequestID, ShouldEqual, rid)
						So(a.WorkerID, ShouldEqual, wid)
					})
				})

				matchingNotifyCases := []struct {
					desc string
					t    time.Time
				}{
					{
						"at a future time",
						t1,
					},
					{
						"at the same time",
						t0,
					},
				}
				for _, c := range matchingNotifyCases {
					Convey(fmt.Sprintf("when the task is notified on the worker %s", c.desc), func() {
						taskUpdate := &TaskRunningRequest{
							RequestID: rid,
							WorkerID:  wid,
							Time:      c.t,
						}
						r.NotifyTaskRunning(ctx, s, scheduler.NullEventSink, taskUpdate)

						Convey("when AssignTasks is called again for the same worker", func() {
							as = r.AssignTasks(ctx, s, t2, scheduler.NullEventSink, &IdleWorker{ID: wid})
							Convey("then it is no longer given the task.", func() {
								So(as, ShouldBeEmpty)
							})
						})
					})
				}

				Convey("when a different task is notified on the worker", func() {
					rid2 := scheduler.RequestID("Request2")
					taskUpdate := &TaskRunningRequest{
						RequestID: rid2,
						WorkerID:  wid,
						Time:      t1,
					}
					r.NotifyTaskRunning(ctx, s, scheduler.NullEventSink, taskUpdate)

					Convey("when AssignTasks is called again for the same worker", func() {
						as = r.AssignTasks(ctx, s, t2, scheduler.NullEventSink, &IdleWorker{ID: wid})
						Convey("then it is no longer given the task.", func() {
							So(as, ShouldBeEmpty)
						})
					})
				})

				Convey("when the task is notified on a different worker", func() {
					wid2 := scheduler.WorkerID("Worker2")
					taskUpdate := &TaskRunningRequest{
						RequestID: rid,
						WorkerID:  wid2,
						Time:      t1,
					}
					r.NotifyTaskRunning(ctx, s, scheduler.NullEventSink, taskUpdate)
					Convey("when AssignTasks is called again for the same worker", func() {
						as := r.AssignTasks(ctx, s, t2, scheduler.NullEventSink, &IdleWorker{ID: wid})
						Convey("then it is no longer given the task.", func() {
							So(as, ShouldBeEmpty)
						})
					})

				})

			})

		})
	})

}

// TestQueuedAssignment tests that a scheduler assignment is queued until
// the relevant worker calls AssignTasks.
func TestQueuedAssignment(t *testing.T) {
	Convey("Given an empty scheduler and reconciler state", t, func() {
		ctx := context.Background()
		t0 := time.Now().Add(-10 * time.Hour)
		r := New()
		s := scheduler.New(t0)
		Convey("given a worker with a label is idle", func() {
			preferredWorkerID := scheduler.WorkerID("Worker1")
			labels := stringset.NewFromSlice("Label1")
			r.AssignTasks(ctx, s, t0, scheduler.NullEventSink, &IdleWorker{preferredWorkerID, labels})
			Convey("given a request is enqueued with that label", func() {
				rid := scheduler.RequestID("Request1")
				taskUpdate := &TaskWaitingRequest{
					EnqueueTime:         t0,
					Time:                t0,
					ProvisionableLabels: labels,
					RequestID:           rid,
				}
				r.NotifyTaskWaiting(ctx, s, scheduler.NullEventSink, taskUpdate)
				Convey("when a different worker without that label calls AssignTasks", func() {
					otherWorkerID := scheduler.WorkerID("Worker2")
					otherWorker := &IdleWorker{otherWorkerID, stringset.New(0)}
					t1 := time.Now().Add(-10 * time.Hour)
					as := r.AssignTasks(ctx, s, t1, scheduler.NullEventSink, otherWorker)
					Convey("then it is given no task.", func() {
						So(as, ShouldBeEmpty)
					})
					Convey("when the labeled worker calls AssignTasks", func() {
						as = r.AssignTasks(ctx, s, t1, scheduler.NullEventSink, &IdleWorker{preferredWorkerID, labels})
						Convey("it is given the task.", func() {
							So(as, ShouldHaveLength, 1)
							So(as[0].RequestID, ShouldEqual, rid)
							So(as[0].WorkerID, ShouldEqual, preferredWorkerID)
							So(as[0].ProvisionRequired, ShouldBeFalse)
						})
						Convey("when the worker queue timeout expires without the preferred worker picking up the task", func() {
							t2 := t1.Add(2 * WorkerQueueTimeout)
							as := r.AssignTasks(ctx, s, t2, scheduler.NullEventSink, otherWorker)
							Convey("then the other worker is given the task.", func() {
								So(as, ShouldHaveLength, 1)
								So(as[0].RequestID, ShouldEqual, rid)
								So(as[0].WorkerID, ShouldEqual, otherWorkerID)
								So(as[0].ProvisionRequired, ShouldBeTrue)
							})
						})
					})

				})
			})
		})

	})
}

func TestTaskError(t *testing.T) {
	Convey("Given an empty reconciler and scheduler state", t, func() {
		ctx := context.Background()
		t0 := time.Unix(0, 0)
		r := New()
		s := scheduler.New(t0)

		Convey("when TaskError is called for a new task", func() {
			taskID := scheduler.RequestID("Task1")
			err := errors.New("an frabjous error occurred")
			r.AddTaskError(taskID, err)

			Convey("when GetCancellations is called", func() {
				c := r.Cancellations(ctx)
				Convey("then it returns the error'ed task.", func() {
					So(c, ShouldHaveLength, 1)
					So(c[0].RequestID, ShouldEqual, taskID)
					So(c[0].WorkerID, ShouldEqual, "")
					So(c[0].ErrorMessage, ShouldContainSubstring, "frabjous")
				})
			})
			Convey("when NotifyRequest is called to abort the task", func() {
				r.NotifyTaskAbsent(ctx, s, scheduler.NullEventSink, &TaskAbsentRequest{RequestID: taskID, Time: t0})
				Convey("when GetCancellations is called", func() {
					c := r.Cancellations(ctx)
					Convey("then it returns nothing.", func() {
						So(c, ShouldBeEmpty)
					})
				})
			})
		})
	})
}
