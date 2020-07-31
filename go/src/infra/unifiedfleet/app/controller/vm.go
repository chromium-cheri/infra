// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	"infra/unifiedfleet/app/model/configuration"
	"infra/unifiedfleet/app/model/inventory"
	"infra/unifiedfleet/app/util"
)

// ListFreeVMs lists the vms
func ListFreeVMs(ctx context.Context, pageSize int32, filter string) ([]*ufsAPI.FreeVM, error) {
	var filterMap map[string][]interface{}
	var err error
	if filter != "" {
		filterMap, err = getFilterMap(filter, getFreeVMFieldName)
		if err != nil {
			return nil, errors.Annotate(err, "Failed to read filter for listing vms").Err()
		}
	}

	res := make([]*ufsAPI.FreeVM, 0, pageSize)
	lses, _, err := inventory.ListFreeMachineLSEs(ctx, pageSize, "", filterMap)
	if err != nil {
		return nil, errors.Annotate(err, "fail to list free hosts").Err()
	}
	var total int32
	for _, lse := range lses {
		logging.Debugf(ctx, "processing lse %s", lse.GetName())
		dhcp, err := configuration.GetDHCPConfig(ctx, lse.GetHostname())
		if err != nil && !util.IsNotFoundError(err) {
			return nil, errors.Annotate(err, "Fail to query dhcpHost").Err()
		}
		r := &ufsAPI.FreeVM{
			MachineLseId: lse.GetName(),
			Slots:        lse.GetChromeBrowserMachineLse().GetVmCapacity() - int32(len(lse.GetChromeBrowserMachineLse().GetVms())),
			Lab:          lse.GetLab(),
			VlanId:       dhcp.GetVlan(),
		}
		res = append(res, r)
		total += r.GetSlots()
		if total >= pageSize {
			break
		}
	}
	return res, nil
}

func getFreeVMFieldName(input string) (string, error) {
	var field string
	input = strings.TrimSpace(input)
	switch strings.ToLower(input) {
	case util.LabFilterName:
		field = "lab"
	case util.ManufacturerFilterName:
		field = "manufacturer"
	default:
		return "", status.Errorf(codes.InvalidArgument, "Invalid field name %s - field name for vm are lab/manufacturer", input)
	}
	return field, nil
}
