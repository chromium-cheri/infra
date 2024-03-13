// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package costserver

import (
	"context"
	"errors"

	fleetcostpb "infra/cros/fleetcost/api"
)

// GetCostDetail gets information about a device.
func (f *FleetCostFrontend) GetCostDetail(ctx context.Context, _ *fleetcostpb.GetCostDetailRequest) (*fleetcostpb.GetCostDetailResponse, error) {
	return nil, errors.New("not yet implemented")
}
