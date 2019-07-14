// Copyright 2019 The LUCI Authors.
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
	"fmt"
	"testing"

	"github.com/golang/protobuf/proto"
	. "github.com/smartystreets/goconvey/convey"
	"golang.org/x/net/context"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/app/frontend/internal/fakes"
	"infra/libs/skylab/inventory"
)

func TestIfSkipUpdate(t *testing.T) {
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	Convey("Check ifSkipUpdate for empty old labels", t, func() {
		labels := newSchedulableLabels("b1", "m1", "v1", "b1")
		d, err := proto.Marshal(labels)
		if err != nil {
			t.Errorf(err.Error())
		}
		req := fleet.UpdateDutLabelsRequest{
			DutId:  "DUT",
			Labels: d,
			Reason: "",
		}
		req2, err := unpackUpdateDutLabelsRequest(&req)
		fmt.Println(req2)
		skip := ifSkipLabelUpdate(ctx, req2)
		So(skip, ShouldBeFalse)
	})

	Convey("Check ifSkipUpdate for invalid old labels", t, func() {
		labels := newSchedulableLabels("b1", "m1", "v1", "b1")
		oldLabels := newSchedulableLabels("b2", "m2", "v1", "b1")
		req, err := genRequest(labels, oldLabels)
		if err != nil {
			t.Errorf(err.Error())
		}
		skip := ifSkipLabelUpdate(ctx, *req)
		So(skip, ShouldBeFalse)
	})

	Convey("ifSkipUpdate returns true with only different device config", t, func() {
		pIDs := []string{"board1"}
		mIDs := []string{"model1"}
		vIDs := []string{"variant1"}
		bIDs := []string{"brand1"}
		GPUs := []string{"gpu1"}
		prepareSyncHelper(ctx, tf.FakeGitiles, pIDs, mIDs, vIDs, bIDs, GPUs)

		labels := newSchedulableLabels(pIDs[0], mIDs[0], vIDs[0], bIDs[0])
		*labels.GetCapabilities().GpuFamily = "gpu2"
		oldLabels := newSchedulableLabels(pIDs[0], mIDs[0], vIDs[0], bIDs[0])
		*oldLabels.GetCapabilities().GpuFamily = "gpu1"
		req, err := genRequest(labels, oldLabels)
		So(err, ShouldBeNil)
		skip := ifSkipLabelUpdate(ctx, *req)
		So(skip, ShouldBeTrue)
	})

	Convey("ifSkipUpdate returns false when device config is different but not recorded in datastore", t, func() {
		pIDs := []string{"board1"}
		mIDs := []string{"model1"}
		vIDs := []string{"variant1"}
		bIDs := []string{"brand1"}
		GPUs := []string{"gpu1"}
		prepareSyncHelper(ctx, tf.FakeGitiles, pIDs, mIDs, vIDs, bIDs, GPUs)

		labels := newSchedulableLabels("board2", mIDs[0], vIDs[0], bIDs[0])
		*labels.GetCapabilities().GpuFamily = "gpu2"
		*labels.GetPeripherals().Chameleon = false
		oldLabels := newSchedulableLabels("board2", mIDs[0], vIDs[0], bIDs[0])
		*oldLabels.GetCapabilities().GpuFamily = "gpu1"
		*oldLabels.GetPeripherals().Chameleon = true
		req, err := genRequest(labels, oldLabels)
		So(err, ShouldBeNil)
		skip := ifSkipLabelUpdate(ctx, *req)
		So(skip, ShouldBeFalse)
	})

	Convey("ifSkipUpdate returns false with not only different device config", t, func() {
		pIDs := []string{"board1"}
		mIDs := []string{"model1"}
		vIDs := []string{"variant1"}
		bIDs := []string{"brand1"}
		GPUs := []string{"gpu1"}
		prepareSyncHelper(ctx, tf.FakeGitiles, pIDs, mIDs, vIDs, bIDs, GPUs)

		labels := newSchedulableLabels(pIDs[0], mIDs[0], vIDs[0], bIDs[0])
		*labels.GetCapabilities().GpuFamily = "gpu2"
		*labels.GetPeripherals().Chameleon = false
		oldLabels := newSchedulableLabels(pIDs[0], mIDs[0], vIDs[0], bIDs[0])
		*oldLabels.GetCapabilities().GpuFamily = "gpu1"
		*oldLabels.GetPeripherals().Chameleon = true
		req, err := genRequest(labels, oldLabels)
		So(err, ShouldBeNil)
		skip := ifSkipLabelUpdate(ctx, *req)
		So(skip, ShouldBeFalse)
	})
}

func genRequest(l, oldL *inventory.SchedulableLabels) (*updateDutLabelsRequest, error) {
	d, err := proto.Marshal(l)
	if err != nil {
		return nil, err
	}
	oldD, err := proto.Marshal(oldL)
	if err != nil {
		return nil, err
	}
	req := fleet.UpdateDutLabelsRequest{
		DutId:     "DUT",
		Labels:    d,
		Reason:    "",
		OldLabels: oldD,
	}
	req2, err := unpackUpdateDutLabelsRequest(&req)
	if err != nil {
		return nil, err
	}
	return &req2, nil
}

func prepareSyncHelper(ctx context.Context, fg *fakes.GitilesClient, pIDs, mIDs, vIDs, bIDs, GPUs []string) {
	err := setDeviceConfigsHelper(ctx, fg, pIDs, mIDs, vIDs, bIDs, GPUs)
	So(err, ShouldBeNil)
	deviceConfigs, err := GetDeviceConfig(ctx, fg)
	So(err, ShouldBeNil)
	err = SaveDeviceConfig(ctx, deviceConfigs)
	So(err, ShouldBeNil)
}
