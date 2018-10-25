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
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/proto/google"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/app/clients"
	"infra/appengine/crosskylabadmin/app/config"
)

func TestEnsureBackgroundTasks(t *testing.T) {
	Convey("with 2 known bots", t, func() {
		tf, cleanup := newTestFixture(t)
		defer cleanup()
		setKnownBots(tf, []string{"dut_1", "dut_2"})

		Convey("EnsureBackgroundTasks for unknown bot creates no tasks", func() {
			resp, err := tf.Tasker.EnsureBackgroundTasks(tf.C, &fleet.EnsureBackgroundTasksRequest{
				Type:      fleet.TaskType_Reset,
				Selectors: makeBotSelectorForDuts([]string{"dut_3"}),
			})
			So(err, ShouldBeNil)
			So(resp.BotTasks, ShouldBeEmpty)
		})
	})

	Convey("with 2 known bots", t, func() {
		tf, cleanup := newTestFixture(t)
		defer cleanup()
		setKnownBots(tf, []string{"dut_1", "dut_2"})

		Convey("EnsureBackgroundTasks(Reset) for known bot", func() {
			taskCount := 5
			tf.MockSwarming.EXPECT().ListRecentTasks(gomock.Any(), gomock.Any(), "PENDING", taskCount).Return([]*swarming.SwarmingRpcsTaskResult{}, nil)
			for t := 0; t < taskCount; t++ {
				tf.MockSwarming.EXPECT().CreateTask(
					gomock.Any(),
					&createTaskArgsMatcher{
						DutID:        "dut_1",
						DutState:     "needs_reset",
						Priority:     10,
						CmdSubString: "-task-name admin_reset",
					},
				).Return(fmt.Sprintf("task_%d", t), nil)
			}

			resp, err := tf.Tasker.EnsureBackgroundTasks(tf.C, &fleet.EnsureBackgroundTasksRequest{
				Type:      fleet.TaskType_Reset,
				Selectors: makeBotSelectorForDuts([]string{"dut_1"}),
				TaskCount: int32(taskCount),
				Priority:  10,
			})

			Convey("returns bot list with requested tasks", func() {
				So(err, ShouldBeNil)
				So(resp.BotTasks, ShouldHaveLength, 1)
				botTasks := resp.BotTasks[0]
				So(botTasks.DutId, ShouldEqual, "dut_1")
				So(botTasks.Tasks, ShouldHaveLength, 5)
				for _, t := range botTasks.Tasks {
					So(t.Type, ShouldEqual, fleet.TaskType_Reset)
					So(t.TaskUrl, ShouldNotBeNil)
				}
			})
		})
	})

	Convey("with 2 known bots", t, func() {
		tf, cleanup := newTestFixture(t)
		defer cleanup()
		setKnownBots(tf, []string{"dut_1", "dut_2"})

		Convey("EnsureBackgroundTasks(Reset) for known bot with existing tasks", func() {
			oldTaskIDs := []string{"old_task_0", "old_task_1"}
			newTaskIDs := []string{"new_task_0", "new_task_1", "new_task_2"}
			taskIDs := append(oldTaskIDs, newTaskIDs...)
			requestedTaskCount := len(taskIDs)

			existingTasks := make([]*swarming.SwarmingRpcsTaskResult, 0, len(oldTaskIDs))
			for _, tid := range oldTaskIDs {
				existingTasks = append(existingTasks, &swarming.SwarmingRpcsTaskResult{
					BotId:  "bot_dut_1",
					TaskId: tid,
				})
			}
			tf.MockSwarming.EXPECT().ListRecentTasks(gomock.Any(), gomock.Any(), "PENDING", requestedTaskCount).Return(existingTasks, nil)
			for _, tid := range newTaskIDs {
				tf.MockSwarming.EXPECT().CreateTask(gomock.Any(), gomock.Any()).Return(tid, nil)
			}

			resp, err := tf.Tasker.EnsureBackgroundTasks(tf.C, &fleet.EnsureBackgroundTasksRequest{
				Type:      fleet.TaskType_Reset,
				Selectors: makeBotSelectorForDuts([]string{"dut_1"}),
				TaskCount: int32(requestedTaskCount),
				Priority:  10,
			})

			Convey("returns bot list containing existing and newly created tasks", func() {
				So(err, ShouldBeNil)
				So(resp.BotTasks, ShouldHaveLength, 1)
				botTasks := resp.BotTasks[0]
				So(botTasks.DutId, ShouldEqual, "dut_1")

				sort.Strings(taskIDs)
				taskUrls := []string{}
				for _, t := range botTasks.Tasks {
					taskUrls = append(taskUrls, t.TaskUrl)
				}
				sort.Strings(taskUrls)
				So(botTasks.Tasks, ShouldHaveLength, requestedTaskCount)
				for i := range taskIDs {
					So(taskUrls[i], ShouldContainSubstring, taskIDs[i])
				}
			})

		})
	})

	Convey("with a large number of known bots", t, func() {
		tf, cleanup := newTestFixture(t)
		defer cleanup()

		numDuts := 6 * clients.MaxConcurrentSwarmingCalls
		allDuts := make([]string, 0, numDuts)
		taskDuts := make([]string, 0, numDuts/2)
		perDutTaskCount := 6
		for i := 0; i < numDuts; i++ {
			allDuts = append(allDuts, fmt.Sprintf("dut_%d", i))
			if i%2 == 0 {
				taskDuts = append(taskDuts, allDuts[i])
			}
		}
		setKnownBots(tf, allDuts)

		Convey("EnsureBackgroundTasks(Repair) for some of the known bots", func() {
			tf.MockSwarming.EXPECT().ListRecentTasks(gomock.Any(), gomock.Any(), "PENDING", perDutTaskCount).AnyTimes().Return([]*swarming.SwarmingRpcsTaskResult{}, nil)
			for _, d := range taskDuts {
				for i := 0; i < perDutTaskCount; i++ {
					tf.MockSwarming.EXPECT().CreateTask(
						gomock.Any(),
						&createTaskArgsMatcher{
							DutID:        d,
							DutState:     "needs_repair",
							CmdSubString: "-task-name admin_repair",
						},
					).Return(fmt.Sprintf("task_%s_%d", d, i), nil)
				}
			}

			resp, err := tf.Tasker.EnsureBackgroundTasks(tf.C, &fleet.EnsureBackgroundTasksRequest{
				Type:      fleet.TaskType_Repair,
				Selectors: makeBotSelectorForDuts(taskDuts),
				TaskCount: int32(perDutTaskCount),
				Priority:  9,
			})

			Convey("returns bot lists for expected duts with the right number of tasks", func() {
				So(err, ShouldBeNil)
				So(resp.BotTasks, ShouldHaveLength, len(taskDuts))
				gotDuts := []string{}
				taskCount := 0
				for _, bt := range resp.BotTasks {
					gotDuts = append(gotDuts, bt.DutId)
					taskCount += len(bt.Tasks)
				}
				sort.Strings(gotDuts)
				sort.Strings(taskDuts)
				So(gotDuts, ShouldResemble, taskDuts)
				So(taskCount, ShouldEqual, perDutTaskCount*len(taskDuts))
			})
		})
	})
}

func TestTriggerRepairOnIdle(t *testing.T) {
	Convey("with one known bot with no task history", t, func() {
		tf, cleanup := newTestFixture(t)
		defer cleanup()

		setKnownBots(tf, []string{"dut_1"})
		tf.MockSwarming.EXPECT().ListRecentTasks(gomock.Any(), gomock.Any(), "PENDING", gomock.Any()).Return([]*swarming.SwarmingRpcsTaskResult{}, nil)
		tf.MockSwarming.EXPECT().ListSortedRecentTasksForBot(gomock.Any(), gomock.Eq("bot_dut_1"), gomock.Any()).Return([]*swarming.SwarmingRpcsTaskResult{}, nil)
		tf.MockSwarming.EXPECT().CreateTask(
			gomock.Any(),
			&createTaskArgsMatcher{
				DutID:        "dut_1",
				Priority:     20,
				CmdSubString: "-task-name admin_repair",
			},
		).Return("task_1", nil)

		Convey("TriggerRepairOnIdle triggers a task for the dut", func() {
			resp, err := tf.Tasker.TriggerRepairOnIdle(tf.C, &fleet.TriggerRepairOnIdleRequest{
				Selectors:    []*fleet.BotSelector{},
				IdleDuration: google.NewDuration(4),
				Priority:     20,
			})
			So(err, ShouldBeNil)
			So(resp.BotTasks, ShouldHaveLength, 1)
			botTask := resp.BotTasks[0]
			So(botTask.DutId, ShouldEqual, "dut_1")
			So(botTask.Tasks, ShouldHaveLength, 1)
		})
	})

	Convey("with one known bot with one task long ago", t, func() {
		tf, cleanup := newTestFixture(t)
		defer cleanup()

		setKnownBots(tf, []string{"dut_1"})
		tf.MockSwarming.EXPECT().ListRecentTasks(gomock.Any(), gomock.Any(), "PENDING", gomock.Any()).Return([]*swarming.SwarmingRpcsTaskResult{}, nil)
		tf.MockSwarming.EXPECT().ListSortedRecentTasksForBot(gomock.Any(), gomock.Eq("bot_dut_1"), gomock.Any()).Return([]*swarming.SwarmingRpcsTaskResult{
			{
				State:       "COMPLETED",
				CompletedTs: "2016-01-02T10:04:05.999999999",
			},
		}, nil)
		tf.MockSwarming.EXPECT().CreateTask(
			gomock.Any(),
			&createTaskArgsMatcher{
				DutID:        "dut_1",
				CmdSubString: "-task-name admin_repair",
			},
		).Return("task_1", nil)

		Convey("TriggerRepairOnIdle triggers a task for the dut", func() {
			resp, err := tf.Tasker.TriggerRepairOnIdle(tf.C, &fleet.TriggerRepairOnIdleRequest{
				Selectors:    []*fleet.BotSelector{},
				IdleDuration: google.NewDuration(4),
				Priority:     20,
			})
			So(err, ShouldBeNil)
			So(resp.BotTasks, ShouldHaveLength, 1)

			botTask := resp.BotTasks[0]
			So(botTask.DutId, ShouldEqual, "dut_1")
			So(botTask.Tasks, ShouldHaveLength, 1)
		})
	})

	Convey("with one known bot with one task in recent past", t, func() {
		tf, cleanup := newTestFixture(t)
		defer cleanup()

		setKnownBots(tf, []string{"dut_1"})
		tf.MockSwarming.EXPECT().ListRecentTasks(gomock.Any(), gomock.Any(), "PENDING", gomock.Any()).Return([]*swarming.SwarmingRpcsTaskResult{}, nil)
		yyyy, mm, dd := time.Now().Date()
		tf.MockSwarming.EXPECT().ListSortedRecentTasksForBot(gomock.Any(), gomock.Eq("bot_dut_1"), gomock.Any()).Return([]*swarming.SwarmingRpcsTaskResult{
			{
				State:       "COMPLETED",
				CompletedTs: fmt.Sprintf("%04d-%02d-%02dT00:00:00.00000000", yyyy, mm, dd),
			},
		}, nil)

		Convey("TriggerRepairOnIdle does not trigger a task", func() {
			resp, err := tf.Tasker.TriggerRepairOnIdle(tf.C, &fleet.TriggerRepairOnIdleRequest{
				Selectors:    []*fleet.BotSelector{},
				IdleDuration: google.NewDuration(4 * 24 * time.Hour),
				Priority:     20,
			})
			So(err, ShouldBeNil)
			So(resp.BotTasks, ShouldHaveLength, 1)
			botTask := resp.BotTasks[0]
			So(botTask.Tasks, ShouldHaveLength, 0)
		})
	})

	Convey("with one known bot with one running task", t, func() {
		tf, cleanup := newTestFixture(t)
		defer cleanup()

		setKnownBots(tf, []string{"dut_1"})
		tf.MockSwarming.EXPECT().ListRecentTasks(gomock.Any(), gomock.Any(), "PENDING", gomock.Any()).Return([]*swarming.SwarmingRpcsTaskResult{}, nil)
		tf.MockSwarming.EXPECT().ListSortedRecentTasksForBot(
			gomock.Any(), gomock.Eq("bot_dut_1"), gomock.Any(),
		).Return([]*swarming.SwarmingRpcsTaskResult{{State: "RUNNING"}}, nil)

		Convey("TriggerRepairOnIdle does not trigger a task", func() {
			resp, err := tf.Tasker.TriggerRepairOnIdle(tf.C, &fleet.TriggerRepairOnIdleRequest{
				Selectors:    []*fleet.BotSelector{},
				IdleDuration: google.NewDuration(4 * 24 * time.Hour),
				Priority:     20,
			})
			So(err, ShouldBeNil)
			So(resp.BotTasks, ShouldHaveLength, 1)
			botTask := resp.BotTasks[0]
			So(botTask.Tasks, ShouldHaveLength, 0)
		})
	})
}

func TestTriggerRepairOnRepairFailed(t *testing.T) {
	Convey("with one known bot in state ready", t, func() {
		tf, cleanup := newTestFixture(t)
		defer cleanup()
		setKnownBots(tf, []string{"dut_1"})

		Convey("TriggerRepairOnRepairFailed does not trigger a task for the dut", func() {
			resp, err := tf.Tasker.TriggerRepairOnRepairFailed(tf.C, &fleet.TriggerRepairOnRepairFailedRequest{
				Selectors:           []*fleet.BotSelector{},
				TimeSinceLastRepair: google.NewDuration(24 * time.Hour),
				Priority:            20,
			})
			So(err, ShouldBeNil)
			So(resp.BotTasks, ShouldHaveLength, 1)

			botTask := resp.BotTasks[0]
			So(botTask.Tasks, ShouldHaveLength, 0)
		})
	})

	Convey("with one known bot in state repair_failed", t, func() {
		tf, cleanup := newTestFixture(t)
		defer cleanup()
		setKnownBotsInState(tf, []string{"dut_1"}, "repair_failed")

		Convey("TriggerRepairOnRepairFailed triggers a task for the dut", func() {
			tf.MockSwarming.EXPECT().ListRecentTasks(gomock.Any(), gomock.Any(), "", gomock.Any()).Return([]*swarming.SwarmingRpcsTaskResult{}, nil)
			tf.MockSwarming.EXPECT().CreateTask(
				gomock.Any(),
				&createTaskArgsMatcher{
					DutID:        "dut_1",
					CmdSubString: "-task-name admin_repair",
				},
			).Return("task_1", nil)

			resp, err := tf.Tasker.TriggerRepairOnRepairFailed(tf.C, &fleet.TriggerRepairOnRepairFailedRequest{
				Selectors:           []*fleet.BotSelector{},
				TimeSinceLastRepair: google.NewDuration(24 * time.Hour),
				Priority:            20,
			})
			So(err, ShouldBeNil)
			So(resp.BotTasks, ShouldHaveLength, 1)
			botTask := resp.BotTasks[0]
			So(botTask.Tasks, ShouldHaveLength, 1)
		})
	})

	// TODO(pprabhu) Add a case with an outstanding repair task.
	// TODO(pprabhu) Add a case where the intial repair task has completed,
	// but is within TimeSinceLastRepair. No new tasks should be created,
	// and no task should be returned.
	// TODO(pprabhu) Add a case where the initial repair task times out instead of completing.
	// TODO(pprabhu) Add a case where the initial repair task is killed instead of completing.
}

// setKnownBots refreshes the internal state of the services under test so that
// the provided duts in ready state are known to the services.
func setKnownBots(tf testFixture, duts []string) {
	setKnownBotsInState(tf, duts, "ready")
}

// setKnownBots refreshes the internal state of the services under test so that
// the provided duts are known to the services.
func setKnownBotsInState(tf testFixture, duts []string, state string) {
	// Clone tf so that MockSwarming interactions do not intefere with the
	// actual test.
	tf, cleanup := tf.CloneWithFreshMocks()
	defer cleanup()

	bots := make([]*swarming.SwarmingRpcsBotInfo, 0, len(duts))
	for _, d := range duts {
		bots = append(bots, botForDUT(d, state, ""))
	}

	tf.MockSwarming.EXPECT().ListAliveBotsInPool(
		gomock.Any(), gomock.Eq(config.Get(tf.C).Swarming.BotPool), gomock.Any(),
	).AnyTimes().Return(bots, nil)
	expectDefaultPerBotRefresh(tf)

	resp, err := tf.Tracker.RefreshBots(tf.C, &fleet.RefreshBotsRequest{})
	So(err, ShouldBeNil)
	So(resp.DutIds, ShouldHaveLength, len(duts))
}
