// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"

	api "infra/unifiedfleet/api/v1/rpc"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

// GetPublicChromiumTestStatus returns whether the given the test parameters are for a public chromium test.
// TODO - Implement method
func (fs *FleetServerImpl) GetPublicChromiumTestStatus(ctx context.Context, req *api.GetPublicChromiumTestStatusRequest) (response *ufsAPI.GetPublicChromiumTestStatusResponse, err error) {
	return nil, nil
}

// GetPublicChromiumTestValidity returns whether the given the test parameters are for a valid public chromium test.
// TODO - Implement method
func (fs *FleetServerImpl) GetPublicChromiumTestValidity(ctx context.Context, req *api.GetPublicChromiumTestValidityRequest) (response *ufsAPI.GetPublicChromiumTestValidityResponse, err error) {
	return nil, nil
}
