// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller_test

import (
	"context"
	"testing"

	"infra/cros/fleetcost/internal/costserver/controller"
	"infra/cros/fleetcost/internal/costserver/testsupport"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

// TestGetCachedDUTByHostname tests getting and putting a cached DUT by hostname.
func TestGetCachedDUTByHostname(t *testing.T) {
	t.Parallel()

	tf := testsupport.NewFixture(context.Background(), t)

	if err := controller.PutCachedDUTByHostname(tf.Ctx, "fake-dut", &ufsAPI.GetDeviceDataResponse{
		ResourceType: ufsAPI.GetDeviceDataResponse_RESOURCE_TYPE_CHROMEOS_DEVICE,
	}); err != nil {
		t.Errorf("unexpected error: %s", err)
	}

	getDeviceDataResponse, err := controller.GetCachedDUTByHostname(tf.Ctx, "fake-dut")
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}

	if getDeviceDataResponse.GetResourceType() != ufsAPI.GetDeviceDataResponse_RESOURCE_TYPE_CHROMEOS_DEVICE {
		t.Errorf("device data response resource type is incorrect %q", getDeviceDataResponse.GetResourceType().String())
	}
}
