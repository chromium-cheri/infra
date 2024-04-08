// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testscenarios

import (
	"context"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"

	fleetcostAPI "infra/cros/fleetcost/api/rpc"
	"infra/cros/fleetcost/internal/costserver/testsupport"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

// TestNonexistentDUT tests trying to get the cost of a DUT that doesn't exist.
func TestNonexistentDUT(t *testing.T) {
	t.Parallel()

	tf := testsupport.NewFixture(context.Background(), t)

	response := &ufsAPI.GetDeviceDataResponse{}

	tf.MockUFS.EXPECT().GetDeviceData(gomock.Any(), gomock.Any()).Return(response, nil)

	_, err := tf.Frontend.GetCostResult(tf.Ctx, &fleetcostAPI.GetCostResultRequest{
		Hostname: "fake-octopus-dut-1",
	})
	// TODO(gregorynisbet): Make this test a little smarter and look at the
	//                      GCP-reported error status too.
	if ok := strings.Contains(testsupport.ErrorToString(err), "find a valid resource type"); !ok {
		t.Errorf("unexpected error: %s", err)
	}
}
