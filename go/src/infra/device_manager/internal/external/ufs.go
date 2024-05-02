// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package external

import (
	"context"
	"fmt"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"

	"infra/cros/dutstate"
	"infra/libs/skylab/inventory/swarming"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// UFSClient interface provides a subset of UFS methods relevant to Device
// Manager. This provides an interface for testing and to add additional
// UFS methods as requirements evolve.
type UFSClient interface {
	GetDeviceData(context.Context, *ufsAPI.GetDeviceDataRequest, ...grpc.CallOption) (*ufsAPI.GetDeviceDataResponse, error)
	ListMachines(context.Context, *ufsAPI.ListMachinesRequest, ...grpc.CallOption) (*ufsAPI.ListMachinesResponse, error)
	ListMachineLSEs(context.Context, *ufsAPI.ListMachineLSEsRequest, ...grpc.CallOption) (*ufsAPI.ListMachineLSEsResponse, error)
}

// NewUFSClient creates a new client to access UFS.
func NewUFSClient(ctx context.Context, ufsHostname string) (ufsAPI.FleetClient, error) {
	if ufsHostname == "" {
		return nil, errors.Reason("NewUFSClient: must provide ufs service hostname").Err()
	}
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(auth.CloudOAuthScopes...))
	if err != nil {
		return nil, errors.Annotate(err, "NewUFSClient: failed to get RPC transport to UFS service").Err()
	}
	return ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C: &http.Client{
			Transport: t,
		},
		Host: ufsHostname,
	}), nil
}

// SetupContext sets up context with a UFS namespace.
func SetupContext(ctx context.Context, namespace string) context.Context {
	md := metadata.Pairs(ufsUtil.Namespace, namespace)
	return metadata.NewOutgoingContext(ctx, md)
}

// GetBotDimensions gets all Swarming dimensions of a bot.
func GetBotDimensions(ctx context.Context, client ufsAPI.FleetClient, deviceData *ufspb.ChromeOSDeviceData) swarming.Dimensions {
	reportFunc := func(e error) { logging.Infof(ctx, "sanitize dimensions: %s", e) }
	ds := dutstate.Read(ctx, client, deviceData.GetLabConfig().GetName())

	c := deviceData.GetDutV1().GetCommon()
	dims := swarming.Convert(c.GetLabels())
	dims["dut_id"] = []string{c.GetId()}
	dims["dut_name"] = []string{c.GetHostname()}
	if v := c.GetHwid(); v != "" {
		dims["hwid"] = []string{v}
	}
	if v := c.GetSerialNumber(); v != "" {
		dims["serial_number"] = []string{v}
	}
	if v := c.GetLocation(); v != nil {
		location := fmt.Sprintf("%s-row%d-rack%d-host%d",
			v.GetLab().GetName(), v.GetRow(), v.GetRack(), v.GetHost())
		dims["location"] = []string{location}
	}
	dims["dut_state"] = []string{string(ds.State)}
	dims["ufs_zone"] = []string{deviceData.GetLabConfig().GetZone()}

	// Only expose the label when there is a valid value for logical zone.
	if deviceData.GetLabConfig().GetLogicalZone() != ufspb.LogicalZone_LOGICAL_ZONE_UNSPECIFIED {
		dims["logical_zone"] = []string{deviceData.GetLabConfig().GetLogicalZone().String()}
	}
	swarming.Sanitize(dims, reportFunc)
	return dims
}
