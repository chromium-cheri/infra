// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package costserver

import (
	"context"

	fleetcostAPI "go.chromium.org/infra/cros/fleetcost/api/rpc"
	"go.chromium.org/luci/common/errors"
)

// CreateVariable creates a global variable.
func (f *FleetCostFrontend) CreateVariable(ctx context.Context, request *fleetcostAPI.CreateVariableRequest) (*fleetcostAPI.CreateVariableResponse, error) {
	return nil, errors.New("not yet implemented")
}
