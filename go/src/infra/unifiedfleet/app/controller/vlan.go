// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"

	"go.chromium.org/luci/common/logging"
	crimsonconfig "go.chromium.org/luci/machine-db/api/config/v1"

	ufspb "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/model/configuration"
	"infra/unifiedfleet/app/model/datastore"
	"infra/unifiedfleet/app/model/registration"
	"infra/unifiedfleet/app/util"
)

// ImportVlans implements the logic of importing vlans and related info to backend storage.
//
// The function will return the last error if there's one.
func ImportVlans(ctx context.Context, vlans []*crimsonconfig.VLAN, pageSize int) (*datastore.OpResults, *datastore.OpResults, error) {
	logging.Debugf(ctx, "processing vlans")
	IPs := make([]*ufspb.IP, 0)
	vs := make([]*ufspb.Vlan, len(vlans))
	for i, vlan := range vlans {
		vlanName := util.GetBrowserLabVlanName(vlan.GetId())
		ips, length, err := util.ParseVlan(vlan)
		if err != nil {
			return nil, nil, err
		}
		for _, ip := range ips {
			ip.Vlan = vlanName
			IPs = append(IPs, ip)
		}
		vs[i] = &ufspb.Vlan{
			Name:        vlanName,
			Description: vlan.GetAlias(),
			CapacityIp:  int32(length),
			VlanAddress: vlan.GetCidrBlock(),
		}
	}
	vlanRes := make(datastore.OpResults, 0)
	ipRes := make(datastore.OpResults, 0)
	var errRes error
	logging.Debugf(ctx, "Importing %d vlans", len(vs))
	for i := 0; ; i += pageSize {
		end := util.Min(i+pageSize, len(vs))
		logging.Debugf(ctx, "importing vlan %dth - %dth", i, end-1)
		res, err := registration.ImportVlans(ctx, vs[i:end])
		if err != nil {
			errRes = err
		}
		vlanRes = append(vlanRes, *res...)
		if i+pageSize >= len(vs) {
			break
		}
	}

	logging.Debugf(ctx, "Importing %d ips", len(IPs))
	for i := 0; ; i += pageSize {
		end := util.Min(i+pageSize, len(IPs))
		logging.Debugf(ctx, "importing ip %dth - %dth", i, end-1)
		res, err := configuration.ImportIPs(ctx, IPs[i:end])
		if err != nil {
			errRes = err
		}
		ipRes = append(ipRes, *res...)
		if i+pageSize >= len(IPs) {
			break
		}
	}
	return &vlanRes, &ipRes, errRes
}
