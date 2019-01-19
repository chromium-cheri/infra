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

package frontend

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/appengine/gaetesting"

	qscheduler "infra/appengine/qscheduler-swarming/api/qscheduler/v1"
	"infra/appengine/qscheduler-swarming/app/frontend/internal/batcher"
	"infra/appengine/qscheduler-swarming/app/frontend/internal/operations"
	"infra/qscheduler/qslib/tutils"

	swarming "infra/swarming"
)

func TestAssignTasks(t *testing.T) {
	Convey("Given a testing context with a scheduler pool", t, func() {
		ctx := gaetesting.TestingContext()
		poolID := "Pool1"
		admin := &QSchedulerAdminServerImpl{}
		sch := &QSchedulerServerImpl{}
		_, err := admin.CreateSchedulerPool(ctx, &qscheduler.CreateSchedulerPoolRequest{
			PoolId: poolID,
			Config: &qscheduler.SchedulerPoolConfig{
				Labels: []string{"label1"},
			},
		})
		So(err, ShouldBeNil)

		Convey("with an idle task that has been notified", func() {
			taskID := "Task1"
			req := swarming.NotifyTasksRequest{
				SchedulerId: poolID,
				Notifications: []*swarming.NotifyTasksItem{
					{
						Time: tutils.TimestampProto(time.Now()),
						Task: &swarming.TaskSpec{
							Id:    taskID,
							State: swarming.TaskState_PENDING,
							Slices: []*swarming.SliceSpec{
								{},
							},
						},
					},
				},
			}
			_, err := sch.NotifyTasks(ctx, &req)
			So(err, ShouldBeNil)

			Convey("when AssignTasks is called with an idle bot", func() {
				botID := "Bot1"
				req := swarming.AssignTasksRequest{
					SchedulerId: poolID,
					Time:        tutils.TimestampProto(time.Now()),
					IdleBots: []*swarming.IdleBot{
						{BotId: botID, Dimensions: []string{"label1"}},
					},
				}
				resp, err := sch.AssignTasks(ctx, &req)
				Convey("then the task is assigned to the bot.", func() {
					So(err, ShouldBeNil)
					So(resp.Assignments, ShouldHaveLength, 1)
					So(resp.Assignments[0].BotId, ShouldEqual, botID)
					So(resp.Assignments[0].TaskId, ShouldEqual, taskID)
				})
			})
		})

		Convey("when AssignTasks is called with an idle bot that doesn't have needed dimensions", func() {
			botID := "Bot1"
			req := swarming.AssignTasksRequest{
				SchedulerId: poolID,
				Time:        tutils.TimestampProto(time.Now()),
				IdleBots: []*swarming.IdleBot{
					{BotId: botID},
				},
			}
			resp, err := sch.AssignTasks(ctx, &req)
			Convey("then an error is returned.", func() {
				So(resp, ShouldBeNil)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "does not have all scheduler dimensions")
			})
		})
	})
}

// TODO(akeshet): Move this to whichever package GetProvisionableLabels ends up in.
func TestGetProvisionableLabels(t *testing.T) {
	cases := []struct {
		caseName        string
		sliceDimensions [][]string
		expected        []string
		errorExpected   bool
	}{
		// 0 slices should return an error.
		{
			"Given a task notification with 0 slices",
			nil,
			nil,
			true,
		},
		// 1 slice should return an empty dimension list.
		{
			"Given a task notification with 1 slice",
			[][]string{{"dimension1"}},
			[]string{},
			false,
		},
		// 2 slices where second one is not a subset of first should return an error.
		{
			"Given a task notification with 2 slices, where second slice dimensions are not subset of first",
			[][]string{
				{"common dimension"},
				{"common dimensions", "erroneous extra dimension"},
			},
			nil,
			true,
		},
		// 2 slices with well formed dimensions should return provisionable labels.
		{
			"Given a task notification with 2 well formed slices",
			[][]string{
				{"common dimension", "provisionable label 1", "provisionable label 2"},
				{"common dimension"},
			},
			[]string{"provisionable label 1", "provisionable label 2"},
			false,
		},
		// 3 slices should return an error.
		{
			"Given a task notification with 3 slices",
			[][]string{{}, {}, {}},
			nil,
			true,
		},
	}
	for _, c := range cases {
		Convey(c.caseName, t, func() {
			n := &swarming.NotifyTasksItem{}
			n.Task = &swarming.TaskSpec{}
			for _, dims := range c.sliceDimensions {
				newSlice := &swarming.SliceSpec{}
				newSlice.Dimensions = dims
				n.Task.Slices = append(n.Task.Slices, newSlice)
			}
			Convey("when getProvisionableLabels is called, it returns expected value and error.", func() {
				got, gotError := operations.ProvisionableLabels(n)
				So(got, ShouldResemble, c.expected)
				if c.errorExpected {
					So(gotError, ShouldNotBeNil)
				} else {
					So(gotError, ShouldBeNil)
				}
			})
		})
	}
}

func TestGetAccountId(t *testing.T) {
	cases := []struct {
		name            string
		tags            []string
		expectedAccount string
		errorExpected   bool
	}{
		{
			"nil tags",
			nil,
			"",
			false,
		},
		{
			"no relevant tags",
			[]string{"foo:1", "foo:2"},
			"",
			false,
		},
		{
			"one account tag",
			[]string{"qs_account:foo", "foo:2"},
			"foo",
			false,
		},
		{
			"two account tags",
			[]string{"qs_account:foo", "qs_account:bar"},
			"",
			true,
		},
	}
	for _, c := range cases {
		Convey("When a task has "+c.name, t, func() {
			Convey("then getAccountID returns the correct value / error.", func() {
				i := &swarming.NotifyTasksItem{Task: &swarming.TaskSpec{Tags: c.tags}}
				a, err := operations.GetAccountID(i)
				So(a, ShouldEqual, c.expectedAccount)
				if c.errorExpected {
					So(err, ShouldNotBeNil)
				} else {
					So(err, ShouldBeNil)
				}
			})
		})
	}
}

func TestBatcherErrors(t *testing.T) {
	Convey("Given a testing context with a scheduler pool, and a batcher for that pool", t, func() {
		ctx := gaetesting.TestingContext()
		poolID := "Pool1"
		admin := &QSchedulerAdminServerImpl{}
		_, err := admin.CreateSchedulerPool(ctx, &qscheduler.CreateSchedulerPoolRequest{
			PoolId: poolID,
			Config: &qscheduler.SchedulerPoolConfig{
				Labels: []string{"label1"},
			},
		})
		So(err, ShouldBeNil)

		b := batcher.NewForTest(poolID)

		Convey("when a request for a different pool is sent to the batcher, then batcher should panic.", func() {
			f := func() {
				b.NotifyTasks(ctx, &swarming.NotifyTasksRequest{SchedulerId: "OtherPool"})
			}
			So(f, ShouldPanic)
		})

		Convey("context-cancellation on the master request of a batch is propagated correctly to the requests in the batch.", func() {
			// We can reuse req across all requests in this test, as the test
			// doesn't actually depend on the contents of req besides
			// the scheduler id.
			req := swarming.NotifyTasksRequest{SchedulerId: poolID}

			// Ensure there is an inflight batch with 1 request.
			w := b.TWait(1)
			go func() {
				b.NotifyTasks(ctx, &req)
			}()
			w()

			// We will wait for all the second batch requests to return
			// prior to checking their responses.
			wAll := sync.WaitGroup{}
			wAll.Add(2)

			// While the first batch is inflight, ensure that a request becomes
			// the master request of the next batch.
			masterContext, cancel := context.WithCancel(ctx)
			var masterError error
			w = b.TWait(1)
			go func() {
				_, masterError = b.NotifyTasks(masterContext, &req)
				wAll.Done()
			}()
			w()

			// Ensure that another request ends up in the same batch, as
			// the child request.
			var childError error
			w = b.TWait(1)
			go func() {
				_, childError = b.NotifyTasks(ctx, &req)
				wAll.Done()
			}()
			w()

			// When the context is cancelled and both requests have returned,
			// the error on the master context should be the bare error;
			// the error on the child request should indicate it is due to
			// failure on the master context.
			cancel()
			wAll.Wait()
			So(masterError, ShouldNotBeNil)
			So(masterError.Error(), ShouldContainSubstring, "context canceled")
			So(masterError.Error(), ShouldNotContainSubstring, "master")
			So(childError, ShouldNotBeNil)
			So(childError.Error(), ShouldContainSubstring, "master")
		})

		Convey("an error in one request in the batch is propagated correctly.", func() {
			goodRequest := swarming.NotifyTasksRequest{SchedulerId: poolID}

			// Ensure there is an inflight batch with 1 request.
			w := b.TWait(1)
			go func() {
				b.NotifyTasks(ctx, &goodRequest)
			}()
			w()

			// We will wait for all the second batch requests to return
			// prior to checking their responses.
			wAll := sync.WaitGroup{}
			wAll.Add(2)

			badRequest := swarming.AssignTasksRequest{
				SchedulerId: poolID,
				IdleBots: []*swarming.IdleBot{
					{
						BotId: "b1",
					},
				},
			}
			var badResponse *swarming.AssignTasksResponse
			var badError error
			go func() {
				badResponse, badError = b.AssignTasks(ctx, &badRequest)
				wAll.Done()
			}()

			var goodResponse *swarming.NotifyTasksResponse
			var goodError error
			go func() {
				goodResponse, goodError = b.NotifyTasks(ctx, &goodRequest)
				wAll.Done()
			}()

			b.TWrite()
			b.TWrite()
			wAll.Wait()

			So(badResponse, ShouldBeNil)
			So(goodResponse, ShouldBeNil)
			So(badError, ShouldNotBeNil)
			So(badError.Error(), ShouldContainSubstring, "does not have all scheduler dimensions")
			So(badError.Error(), ShouldNotContainSubstring, "error occurred on a separate request in batch")
			So(goodError, ShouldNotBeNil)
			So(goodError.Error(), ShouldContainSubstring, "error occurred on a separate request in batch")
		})
	})
}

func TestBatcherBehavior(t *testing.T) {
	Convey("Given a testing context with a scheduler pool, and a batcher for that pool", t, func() {
		ctx := gaetesting.TestingContext()
		poolID := "Pool1"
		admin := &QSchedulerAdminServerImpl{}
		//sch := &UnbatchedQSchedulerServer{}
		_, err := admin.CreateSchedulerPool(ctx, &qscheduler.CreateSchedulerPoolRequest{
			PoolId: poolID,
			Config: &qscheduler.SchedulerPoolConfig{},
		})
		So(err, ShouldBeNil)

		b := batcher.NewForTest(poolID)

		Convey("when a notification is sent to the batcher", func() {
			taskID := "Task1"
			req := swarming.NotifyTasksRequest{
				SchedulerId: poolID,
				Notifications: []*swarming.NotifyTasksItem{
					{
						Time: tutils.TimestampProto(time.Now()),
						Task: &swarming.TaskSpec{
							Id:    taskID,
							State: swarming.TaskState_PENDING,
							Slices: []*swarming.SliceSpec{
								{},
							},
						},
					},
				},
			}
			wg := sync.WaitGroup{}
			wg.Add(1)
			var resp *swarming.NotifyTasksResponse
			var err error
			go func() {
				resp, err = b.NotifyTasks(ctx, &req)
				wg.Done()
			}()

			Convey("prior to datastore write, request should be blocked.", func() {
				So(resp, ShouldBeNil)
				So(err, ShouldBeNil)
			})

			Convey("upon datastore write, requests should return, and results should be reflected in scheduler.", func() {
				b.TWrite()
				wg.Wait()
				So(resp, ShouldNotBeNil)
				So(err, ShouldBeNil)
				v := &QSchedulerViewServerImpl{}
				inspection, err := v.InspectPool(ctx, &qscheduler.InspectPoolRequest{PoolId: poolID})
				So(err, ShouldBeNil)
				So(inspection.NumWaitingTasks, ShouldEqual, 1)
			})
		})

		Convey("when 3 notifications are sent to the batcher", func() {
			n := 3
			responses := make([]*swarming.NotifyTasksResponse, n)
			errors := make([]error, n)
			w1 := sync.WaitGroup{}
			w1.Add(1)
			w1Once := sync.Once{}
			wAll := sync.WaitGroup{}
			wAll.Add(n)

			for i := 0; i < n; i++ {
				taskID := fmt.Sprintf("Task%d", i)
				req := swarming.NotifyTasksRequest{
					SchedulerId: poolID,
					Notifications: []*swarming.NotifyTasksItem{
						{
							Time: tutils.TimestampProto(time.Now()),
							Task: &swarming.TaskSpec{
								Id:    taskID,
								State: swarming.TaskState_PENDING,
								Slices: []*swarming.SliceSpec{
									{},
								},
							},
						},
					},
				}
				go func(index int) {
					responses[index], errors[index] = b.NotifyTasks(ctx, &req)
					w1Once.Do(func() {
						w1.Done()
					})
					wAll.Done()
				}(i)
			}

			Convey("upon datastore write, 1 request should return, and results should be reflected in scheduler", func() {
				b.TWrite()
				w1.Wait()
				v := &QSchedulerViewServerImpl{}
				inspection, err := v.InspectPool(ctx, &qscheduler.InspectPoolRequest{PoolId: poolID})
				So(err, ShouldBeNil)
				So(inspection.NumWaitingTasks, ShouldEqual, 1)

				Convey("upon a second datastore write, the remaining requests should return and be reflected in scheduler", func() {
					b.TWrite()
					wAll.Wait()
					inspection, err = v.InspectPool(ctx, &qscheduler.InspectPoolRequest{PoolId: poolID})
					So(err, ShouldBeNil)
					So(inspection.NumWaitingTasks, ShouldEqual, 3)
				})
			})
		})
	})
}
