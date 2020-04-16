// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"context"
	"fmt"
	"io"

	"go.chromium.org/luci/common/errors"

	invV2Api "infra/appengine/cros/lab_inventory/api/v1"
	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
)

func (client *inventoryClientV2) BatchUpdateDUTs(ctx context.Context, req *fleet.BatchUpdateDutsRequest, writer io.Writer) error {
	properties := make([]*invV2Api.DeviceProperty, len(req.GetDutProperties()))
	for i, r := range req.GetDutProperties() {
		properties[i] = &invV2Api.DeviceProperty{
			Hostname: r.GetHostname(),
			Pool:     r.GetPool(),
			Rpm: &invV2Api.DeviceProperty_Rpm{
				PowerunitName:   r.GetRpm().GetPowerunitHostname(),
				PowerunitOutlet: r.GetRpm().GetPowerunitOutlet(),
			},
		}
	}
	_, err := client.ic.BatchUpdateDevices(ctx, &invV2Api.BatchUpdateDevicesRequest{
		DeviceProperties: properties,
	})
	if err != nil {
		return errors.Annotate(err, "fail to update Duts").Err()
	}
	fmt.Fprintln(writer, "Successfully batch updated.")
	return nil
}
