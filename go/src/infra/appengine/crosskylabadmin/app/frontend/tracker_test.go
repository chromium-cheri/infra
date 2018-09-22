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
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/data/strpair"
	"golang.org/x/net/context"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/app/clients"
	"infra/appengine/crosskylabadmin/app/clients/mock"
	"infra/appengine/crosskylabadmin/app/config"
)

// TestRefreshAndSummarizeBots tests the RefreshBots-SummarizeBots API.
// This function only validates the DutID field, to ensure that the correct bots are updated/summarized.
// Other tests should verify the other fields of returned bots.
func TestRefreshAndSummarizeBots(t *testing.T) {
	Convey("In testing context", t, FailureHalts, func() {
		c := testingContext()
		fakeSwarming := &fakeSwarmingClient{
			pool:    config.Get(c).Swarming.BotPool,
			taskIDs: map[*clients.SwarmingCreateTaskArgs]string{},
		}
		trackerOld := TrackerServerImpl{
			ClientFactory: func(context.Context, string) (clients.SwarmingClient, error) {
				return fakeSwarming, nil
			},
		}

		mc := gomock.NewController(t)
		defer mc.Finish()
		mockSwarming := mock.NewMockSwarmingClient(mc)
		tracker := TrackerServerImpl{
			ClientFactory: func(context.Context, string) (clients.SwarmingClient, error) {
				return mockSwarming, nil
			},
		}

		Convey("with no swarming duts available", func() {
			mockSwarming.EXPECT().ListAliveBotsInPool(
				gomock.Any(), gomock.Eq(config.Get(c).Swarming.BotPool), gomock.Any(),
			).AnyTimes().Return([]*swarming.SwarmingRpcsBotInfo{}, nil)

			Convey("refresh without filter refreshes no duts", func() {
				refreshed, err := tracker.RefreshBots(c, &fleet.RefreshBotsRequest{})
				So(err, ShouldBeNil)
				So(refreshed.DutIds, ShouldBeEmpty)

			})

			Convey("refresh with empty filter refreshes no duts", func() {
				refreshed, err := tracker.RefreshBots(c, &fleet.RefreshBotsRequest{
					Selectors: makeBotSelectorForDuts([]string{}),
				})
				So(err, ShouldBeNil)
				So(refreshed.DutIds, ShouldBeEmpty)
			})

			Convey("refresh with non-empty filter refreshes no duts", func() {
				refreshed, err := tracker.RefreshBots(c, &fleet.RefreshBotsRequest{
					Selectors: makeBotSelectorForDuts([]string{"dut_1"}),
				})
				So(err, ShouldBeNil)
				So(refreshed.DutIds, ShouldBeEmpty)

				Convey("then summarize without filter summarizes no duts", func() {
					summarized, err := tracker.SummarizeBots(c, &fleet.SummarizeBotsRequest{})
					So(err, ShouldBeNil)
					So(summarized.Bots, ShouldBeEmpty)
				})

				Convey("then summarize with empty filter summarizes no duts", func() {
					summarized, err := tracker.SummarizeBots(c, &fleet.SummarizeBotsRequest{
						Selectors: makeBotSelectorForDuts([]string{}),
					})
					So(err, ShouldBeNil)
					So(summarized.Bots, ShouldBeEmpty)
				})

				Convey("then summarize with non-empty filter summarizes no duts", func() {
					summarized, err := tracker.SummarizeBots(c, &fleet.SummarizeBotsRequest{
						Selectors: makeBotSelectorForDuts([]string{"dut_1"}),
					})
					So(err, ShouldBeNil)
					So(summarized.Bots, ShouldBeEmpty)
				})
			})
		})

		Convey("refreshing available dut with filter refreshes that dut", func() {
			mockSwarming.EXPECT().ListAliveBotsInPool(
				gomock.Any(),
				gomock.Eq(config.Get(c).Swarming.BotPool),
				gomock.Eq(strpair.Map{"dut_id": []string{"dut_1"}}),
			).AnyTimes().Return(
				readyBotsForDutIDs([]string{"dut_1"}),
				nil,
			)
			mockSwarming.EXPECT().ListSortedRecentTasksForBot(
				gomock.Any(), gomock.Any(), gomock.Any(),
			).AnyTimes().Return([]*swarming.SwarmingRpcsTaskResult{}, nil)

			refreshed, err := tracker.RefreshBots(c, &fleet.RefreshBotsRequest{
				Selectors: makeBotSelectorForDuts([]string{"dut_1"}),
			})

			So(err, ShouldBeNil)
			So(refreshed.DutIds, ShouldHaveLength, 1)
			So(refreshed.DutIds, ShouldContain, "dut_1")
		})

		Convey("refreshing available dut without filter refreshes that dut", func() {
			mockSwarming.EXPECT().ListAliveBotsInPool(
				gomock.Any(),
				gomock.Eq(config.Get(c).Swarming.BotPool),
				gomock.Eq(strpair.Map{}),
			).AnyTimes().Return(
				readyBotsForDutIDs([]string{"dut_1"}),
				nil,
			)
			mockSwarming.EXPECT().ListSortedRecentTasksForBot(
				gomock.Any(), gomock.Any(), gomock.Any(),
			).AnyTimes().Return([]*swarming.SwarmingRpcsTaskResult{}, nil)

			refreshed, err := tracker.RefreshBots(c, &fleet.RefreshBotsRequest{})
			So(err, ShouldBeNil)
			So(refreshed.DutIds, ShouldHaveLength, 1)
			So(refreshed.DutIds, ShouldContain, "dut_1")

			Convey("then summarize without filter summarizes that dut", func() {
				summarized, err := trackerOld.SummarizeBots(c, &fleet.SummarizeBotsRequest{})
				So(err, ShouldBeNil)

				duts := extractSummarizedDutIDs(summarized)
				So(duts, ShouldHaveLength, 1)
				So(duts, ShouldContain, "dut_1")
			})

			Convey("then summarize with empty filter summarizes not duts", func() {
				summarized, err := trackerOld.SummarizeBots(c, &fleet.SummarizeBotsRequest{
					Selectors: []*fleet.BotSelector{{}},
				})
				So(err, ShouldBeNil)
				So(summarized.Bots, ShouldBeEmpty)
			})

			Convey("then summarize filtering to available dut summarizes that dut", func() {
				summarized, err := trackerOld.SummarizeBots(c, &fleet.SummarizeBotsRequest{
					Selectors: makeBotSelectorForDuts([]string{"dut_1"}),
				})
				So(err, ShouldBeNil)

				duts := extractSummarizedDutIDs(summarized)
				So(duts, ShouldHaveLength, 1)
				So(duts, ShouldContain, "dut_1")
			})

			Convey("then summarize filtering to unknown dut summarizes no duts", func() {
				summarized, err := trackerOld.SummarizeBots(c, &fleet.SummarizeBotsRequest{
					Selectors: makeBotSelectorForDuts([]string{"dut_2"}),
				})
				So(err, ShouldBeNil)
				So(summarized.Bots, ShouldBeEmpty)
			})
		})

		Convey("with two duts available", func() {
			fakeSwarming.setAvailableDutIDs([]string{"dut_1", "dut_2"})

			Convey("refresh without filter refreshes both duts", func() {
				refreshed, err := trackerOld.RefreshBots(c, &fleet.RefreshBotsRequest{})
				So(err, ShouldBeNil)
				So(refreshed.DutIds, ShouldHaveLength, 2)
				So(refreshed.DutIds, ShouldContain, "dut_1")
				So(refreshed.DutIds, ShouldContain, "dut_2")

				Convey("then summarize without filter summarizes both duts", func() {
					summarized, err := trackerOld.SummarizeBots(c, &fleet.SummarizeBotsRequest{})
					So(err, ShouldBeNil)

					duts := extractSummarizedDutIDs(summarized)
					So(duts, ShouldHaveLength, 2)
					So(duts, ShouldContain, "dut_1")
					So(duts, ShouldContain, "dut_2")
				})
			})

			Convey("refresh with 2 filters matching existing duts refreshes both duts", func() {
				refreshed, err := trackerOld.RefreshBots(c, &fleet.RefreshBotsRequest{
					Selectors: makeBotSelectorForDuts([]string{"dut_1", "dut_2"}),
				})
				So(err, ShouldBeNil)
				So(refreshed.DutIds, ShouldHaveLength, 2)
				So(refreshed.DutIds, ShouldContain, "dut_1")
				So(refreshed.DutIds, ShouldContain, "dut_2")

				Convey("then summarize filtering one available dut and one unknown dut refreshes one dut", func() {
					summarized, err := trackerOld.SummarizeBots(c, &fleet.SummarizeBotsRequest{
						Selectors: makeBotSelectorForDuts([]string{"dut_1", "dut_non_existent"}),
					})
					So(err, ShouldBeNil)

					duts := extractSummarizedDutIDs(summarized)
					So(duts, ShouldHaveLength, 1)
					So(duts, ShouldContain, "dut_1")
				})
			})
		})

		// More DUTs to refresh than WorkPool concurrency.
		Convey("with a large number of duts available", func() {
			numDuts := 3 * clients.MaxConcurrentSwarmingCalls
			dutNames := make([]string, 0, numDuts)
			for i := 0; i < numDuts; i++ {
				dutNames = append(dutNames, fmt.Sprintf("dut_%d", i))
			}
			fakeSwarming.setAvailableDutIDs(dutNames)
			Convey("refresh selecting all the DUTs refreshes all duts", func() {
				refreshed, err := trackerOld.RefreshBots(c, &fleet.RefreshBotsRequest{
					Selectors: makeBotSelectorForDuts(dutNames),
				})
				So(err, ShouldBeNil)
				So(refreshed.DutIds, ShouldHaveLength, numDuts)
				for _, d := range dutNames {
					So(refreshed.DutIds, ShouldContain, d)
				}
			})
		})
	})
}

func TestRefreshAndSummarizeBotsFields(t *testing.T) {
	Convey("In testing context", t, FailureHalts, func() {
		c := testingContext()
		fakeSwarming := &fakeSwarmingClient{
			pool:    config.Get(c).Swarming.BotPool,
			taskIDs: map[*clients.SwarmingCreateTaskArgs]string{},
		}
		tracker := TrackerServerImpl{
			ClientFactory: func(context.Context, string) (clients.SwarmingClient, error) {
				return fakeSwarming, nil
			},
		}

		Convey("with a swarming dut in state needs_reset", func() {
			fakeSwarming.botInfos = make(map[string]*swarming.SwarmingRpcsBotInfo)
			fakeSwarming.botInfos["bot_dut_1"] = &swarming.SwarmingRpcsBotInfo{
				BotId: "bot_dut_1",
				Dimensions: []*swarming.SwarmingRpcsStringListPair{
					{
						Key:   "dut_id",
						Value: []string{"dut_1"},
					},
					{
						Key:   "dut_state",
						Value: []string{"needs_reset"},
					},
				},
			}
			Convey("refresh with empty filter", func() {
				_, err := tracker.RefreshBots(c, &fleet.RefreshBotsRequest{
					Selectors: makeBotSelectorForDuts([]string{}),
				})
				So(err, ShouldBeNil)

				Convey("then summarizing without filter summarizes bot with state needs_reset", func() {
					summarized, err := tracker.SummarizeBots(c, &fleet.SummarizeBotsRequest{
						Selectors: makeBotSelectorForDuts([]string{}),
					})
					So(err, ShouldBeNil)
					So(summarized.Bots, ShouldHaveLength, 1)

					bot := summarized.Bots[0]
					So(bot.DutId, ShouldEqual, "dut_1")
					So(bot.DutState, ShouldEqual, fleet.DutState_NeedsReset)
				})
			})
		})

		Convey("with a swarming dut with no recent tasks", func() {
			fakeSwarming.setAvailableDutIDs([]string{"dut_task_1"})
			Convey("refresh with empty filter", func() {
				_, err := tracker.RefreshBots(c, &fleet.RefreshBotsRequest{
					Selectors: makeBotSelectorForDuts([]string{}),
				})
				So(err, ShouldBeNil)

				Convey("then summarizing without filter summarizes dut with unknown idle duration", func() {
					summarized, err := tracker.SummarizeBots(c, &fleet.SummarizeBotsRequest{
						Selectors: makeBotSelectorForDuts([]string{}),
					})
					So(err, ShouldBeNil)
					So(summarized.Bots, ShouldHaveLength, 1)

					bot := summarized.Bots[0]
					So(bot.DutId, ShouldEqual, "dut_task_1")
					So(bot.IdleDuration, ShouldBeNil)
				})
			})
		})

		Convey("with a swarming dut with one recent completed task", func() {
			fakeSwarming.setAvailableDutIDs([]string{"dut_task_1"})
			fakeSwarming.botTasks["bot_dut_task_1"] = []*swarming.SwarmingRpcsTaskResult{
				{
					State:       "COMPLETED",
					CompletedTs: "2016-01-02T10:04:05.999999999",
				},
			}
			Convey("refresh with empty filter", func() {
				_, err := tracker.RefreshBots(c, &fleet.RefreshBotsRequest{
					Selectors: makeBotSelectorForDuts([]string{}),
				})
				So(err, ShouldBeNil)

				Convey("then summarizing without filter summarizes dut with sane idle duration", func() {
					summarized, err := tracker.SummarizeBots(c, &fleet.SummarizeBotsRequest{
						Selectors: makeBotSelectorForDuts([]string{}),
					})
					So(err, ShouldBeNil)
					So(summarized.Bots, ShouldHaveLength, 1)

					bot := summarized.Bots[0]
					So(bot.DutId, ShouldEqual, "dut_task_1")
					So(bot.IdleDuration, ShouldNotBeNil)
					So(bot.IdleDuration.Seconds, ShouldBeGreaterThan, 0)
				})
			})
		})

		Convey("with a swarming dut with one running task", func() {
			fakeSwarming.setAvailableDutIDs([]string{"dut_task_1"})
			fakeSwarming.botTasks["bot_dut_task_1"] = []*swarming.SwarmingRpcsTaskResult{
				{
					State: "RUNNING",
				},
			}
			Convey("refresh with empty filter", func() {
				_, err := tracker.RefreshBots(c, &fleet.RefreshBotsRequest{
					Selectors: makeBotSelectorForDuts([]string{}),
				})
				So(err, ShouldBeNil)

				Convey("then summarizing without filter summarizes dut with idle duration zero", func() {
					summarized, err := tracker.SummarizeBots(c, &fleet.SummarizeBotsRequest{
						Selectors: makeBotSelectorForDuts([]string{}),
					})
					So(err, ShouldBeNil)
					So(summarized.Bots, ShouldHaveLength, 1)

					bot := summarized.Bots[0]
					So(bot.DutId, ShouldEqual, "dut_task_1")
					So(bot.IdleDuration, ShouldNotBeNil)
					So(bot.IdleDuration.Seconds, ShouldEqual, 0)
					So(bot.IdleDuration.Nanos, ShouldEqual, 0)
				})
			})
		})
	})
}

// extractSummarizedDutIDs extracts the DutIDs of the the summarized bots.
func extractSummarizedDutIDs(resp *fleet.SummarizeBotsResponse) []string {
	var duts []string
	for _, bot := range resp.Bots {
		duts = append(duts, bot.DutId)
	}
	return duts
}
