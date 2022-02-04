// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"

	api "infra/unifiedfleet/api/v1/rpc"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	"infra/unifiedfleet/app/controller"

	"go.chromium.org/luci/common/logging"
)

// CheckFleetTestsPolicy returns whether the given the test parameters are for a valid test.
func (fs *FleetServerImpl) CheckFleetTestsPolicy(ctx context.Context, req *api.CheckFleetTestsPolicyRequest) (response *ufsAPI.CheckFleetTestsPolicyResponse, err error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	validTestResponse := &ufsAPI.CheckFleetTestsPolicyResponse{
		IsTestValid: true,
	}

	// Verify if this is a public test(either the test name is in the allowlist for public tests or the service account of the client is present in the chrome os auth group for public tests)
	isPublicTest, err := controller.IsPublicChromiumTest(ctx, req)

	// Private tests are valid and don't need further validation
	if !isPublicTest {
		return validTestResponse, nil
	}

	err = controller.IsValidPublicChromiumTest(ctx, req)
	if err != nil {
		logging.Errorf(ctx, "Error validating public chromium tests : %s", err.Error())
		return nil, err
	}
	logging.Infof(ctx, "Checking test name validity : %b", true)
	return validTestResponse, nil
}
