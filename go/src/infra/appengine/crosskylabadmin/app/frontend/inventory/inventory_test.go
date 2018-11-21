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

package inventory

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/golang/mock/gomock"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
)

func TestEnsurePoolHealthyFailsWithoutDryrun(t *testing.T) {
	Convey("EnsurePoolHealthy fails without dryrun", t, func() {
		tf, validate := newTestFixture(t)
		defer validate()

		_, err := tf.Inventory.EnsurePoolHealthy(tf.C, &fleet.EnsurePoolHealthyRequest{})
		So(err, ShouldErrLike, status.Errorf(codes.Unimplemented, ""))
	})
}

func TestEnsurePoolHealthyDryrun(t *testing.T) {
	Convey("EnsurePoolHealthy(dryrun) fails with no DutSelector", t, func() {
		tf, validate := newTestFixture(t)
		defer validate()

		_, err := tf.Inventory.EnsurePoolHealthy(tf.C, &fleet.EnsurePoolHealthyRequest{
			Options: &fleet.EnsurePoolHealthyRequest_Options{Dryrun: true},
		})
		So(err, ShouldErrLike, status.Errorf(codes.InvalidArgument, ""))
	})

	Convey("EnsurePoolHealthy succeeds with no changes for empty inventory", t, func() {
		tf, validate := newTestFixture(t)
		defer validate()

		So(setupLabInventoryArchive(tf.FakeGitiles, ""), ShouldBeNil)

		resp, err := tf.Inventory.EnsurePoolHealthy(tf.C, &fleet.EnsurePoolHealthyRequest{
			DutSelector: &fleet.DutSelector{
				Model: "link",
			},
			SparePool:  "suites",
			TargetPool: "cq",
			Options:    &fleet.EnsurePoolHealthyRequest_Options{Dryrun: true},
		})
		So(err, ShouldBeNil)
		So(resp.Changes, ShouldHaveLength, 0)
		So(resp.Failures, ShouldHaveLength, 0)
		So(resp.GetSparePoolStatus().GetSize(), ShouldEqual, 0)
		So(resp.GetSparePoolStatus().GetHealthyCount(), ShouldEqual, 0)
		So(resp.GetTargetPoolStatus().GetSize(), ShouldEqual, 0)
		So(resp.GetTargetPoolStatus().GetHealthyCount(), ShouldEqual, 0)
	})

	Convey("EnsurePoolHealthy succeeds with no swap with exactly one healthy DUT in each pool", t, func() {
		tf, validate := newTestFixture(t)
		defer validate()

		So(setupLabInventoryArchive(tf.FakeGitiles, `
			duts {
				common {
					id: "link_cq"
					hostname: "link_cq"
					labels {
						model: "link"
						critical_pools: DUT_POOL_CQ
					}
				}
			}
			duts {
				common {
					id: "link_suites"
					hostname: "link_suites"
					labels {
						model: "link"
						critical_pools: DUT_POOL_SUITES
					}
				}
			}
	  `), ShouldBeNil)

		expectDutsWithHealth(tf.MockTracker, map[string]fleet.Health{
			"link_cq":     fleet.Health_Healthy,
			"link_suites": fleet.Health_Healthy,
		})

		resp, err := tf.Inventory.EnsurePoolHealthy(tf.C, &fleet.EnsurePoolHealthyRequest{
			DutSelector: &fleet.DutSelector{
				Model: "link",
			},
			SparePool:  "DUT_POOL_SUITES",
			TargetPool: "DUT_POOL_CQ",
			Options:    &fleet.EnsurePoolHealthyRequest_Options{Dryrun: true},
		})
		So(err, ShouldBeNil)
		So(resp.Changes, ShouldHaveLength, 0)
		So(resp.Failures, ShouldHaveLength, 0)
		So(resp.GetSparePoolStatus().GetSize(), ShouldEqual, 1)
		So(resp.GetSparePoolStatus().GetHealthyCount(), ShouldEqual, 1)
		So(resp.GetTargetPoolStatus().GetSize(), ShouldEqual, 1)
		So(resp.GetTargetPoolStatus().GetHealthyCount(), ShouldEqual, 1)
	})
}

func setupLabInventoryArchive(g *FakeGitilesClient, ptext string) error {
	return g.AddArchive(inventoryProject, inventoryBranch, labInventoryPath, []byte(ptext))
}

func expectDutsWithHealth(t *fleet.MockTrackerServer, dutHealths map[string]fleet.Health) {
	ft := &trackerPartialFake{dutHealths}
	t.EXPECT().SummarizeBots(gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(ft.SummarizeBots)
}
