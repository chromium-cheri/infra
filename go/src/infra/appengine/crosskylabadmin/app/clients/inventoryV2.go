// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package clients

import (
	"context"
	"fmt"
	"net/http"

	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"

	invV2Api "infra/appengine/cros/lab_inventory/api/v1"
)

type InventoryV2Client interface {
	GetDutInfoFromV2(ctx context.Context, id, hostname string) (*invV2Api.GetCrosDevicesResponse, error)
}

type inventoryV2ClientImpl struct {
	client invV2Api.InventoryClient
}

func NewInventoryV2Client(ctx context.Context, host string) (InventoryV2Client, error) {
	t, err := auth.GetRPCTransport(ctx, auth.AsCredentialsForwarder)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get RPC transport to inventory service").Err()
	}
	ic := invV2Api.NewInventoryPRPCClient(&prpc.Client{
		C:    &http.Client{Transport: t},
		Host: host,
		Options: &prpc.Options{
			UserAgent: fmt.Sprintf("%s/%s", info.AppID(ctx), info.VersionID(ctx)),
		},
	})
	return &inventoryV2ClientImpl{client: ic}, nil
}

func (ic *inventoryV2ClientImpl) GetDutInfoFromV2(ctx context.Context, id, hostname string) (*invV2Api.GetCrosDevicesResponse, error) {
	var devID *invV2Api.DeviceID
	if id != "" {
		devID = &invV2Api.DeviceID{Id: &invV2Api.DeviceID_ChromeosDeviceId{ChromeosDeviceId: id}}
	} else {
		devID = &invV2Api.DeviceID{Id: &invV2Api.DeviceID_Hostname{Hostname: hostname}}
	}
	req := &invV2Api.GetCrosDevicesRequest{
		Ids: []*invV2Api.DeviceID{devID},
	}
	resp, err := ic.client.GetCrosDevices(ctx, req)
	if err != nil {
		return nil, errors.Annotate(err, "get dut info from inventory V2").Err()
	}
	return resp, nil
}
