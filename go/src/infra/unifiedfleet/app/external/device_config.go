// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package external

import (
	"context"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/chromiumos/infra/proto/go/device"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/grpc"

	invV2Api "infra/appengine/cros/lab_inventory/api/v1"
	ufsdevice "infra/unifiedfleet/api/v1/models/chromeos/device"
	"infra/unifiedfleet/app/model/configuration"
)

// DeviceConfigClient handles read operations for DeviceConfigs
// These functions match the functions in the configuration package, and if
// datastore is the only source for DeviceConfigs, consider deleting this code
type DeviceConfigClient interface {
	GetDeviceConfig(ctx context.Context, cfgID *ufsdevice.ConfigId) (*ufsdevice.Config, error)
	DeviceConfigsExists(ctx context.Context, cfgIDs []*ufsdevice.ConfigId) ([]bool, error)
}

// InventoryDeviceConfigClient exposes methods needed to read from inventory.
// This is used when we dual read from inventory and UFS sources.
type InventoryDeviceConfigClient interface {
	DeviceConfigsExists(ctx context.Context, in *invV2Api.DeviceConfigsExistsRequest, opts ...grpc.CallOption) (*invV2Api.DeviceConfigsExistsResponse, error)
	GetDeviceConfig(ctx context.Context, in *invV2Api.GetDeviceConfigRequest, opts ...grpc.CallOption) (*device.Config, error)
}

// DualDeviceConfigClient uses both inventory and UFS data sources to fetch
// device configs. If it is able to detect a device config in either data
// source, it treat it as existing.
type DualDeviceConfigClient struct {
	inventoryClient InventoryDeviceConfigClient
}

// GetDeviceConfig fetches a specific device config.
func (c *DualDeviceConfigClient) GetDeviceConfig(ctx context.Context, cfgID *ufsdevice.ConfigId) (*ufsdevice.Config, error) {
	crosCfgID, err := ufsToCrosCfgIDProto(cfgID)
	if err != nil {
		return nil, errors.Annotate(err, "failed to convert between ufs and inventory proto, likely proto versions are out of sync").Err()
	}

	req := &invV2Api.GetDeviceConfigRequest{
		ConfigId: crosCfgID,
	}

	resp, err := c.inventoryClient.GetDeviceConfig(ctx, req)
	if err != nil || resp == nil {
		logging.Debugf(ctx, "request for cfg: %v was not found with error: %s. falling back to ufs datastore", cfgID, err)

		return configuration.GetDeviceConfig(ctx, cfgID)
	}

	return crosToUFSDeviceConfigProto(resp)
}

// DeviceConfigsExists detects whether any number of configs exist. The return
// is an array of booleans, where the ith boolean represents the existance of
// the ith config.
func (c *DualDeviceConfigClient) DeviceConfigsExists(ctx context.Context, cfgIDs []*ufsdevice.ConfigId) ([]bool, error) {
	crosCfgIDs := make([]*device.ConfigId, len(cfgIDs))
	for i, cfgID := range cfgIDs {
		crosCfgID, err := ufsToCrosCfgIDProto(cfgID)
		if err != nil {
			return nil, errors.Annotate(err, "failed to convert between ufs and inventory proto, likely proto versions are out of sync").Err()
		}
		crosCfgIDs[i] = crosCfgID
	}

	req := &invV2Api.DeviceConfigsExistsRequest{
		ConfigIds: crosCfgIDs,
	}
	resp, err := c.inventoryClient.DeviceConfigsExists(ctx, req)

	if err != nil || resp == nil {
		logging.Debugf(ctx, "request for cfg ids: %v was not found with error: %s. falling back to ufs datastore", cfgIDs, err)

		return configuration.DeviceConfigsExist(ctx, cfgIDs)
	}

	return mapToSlice(resp.Exists), err

}

// ufsToCrosCfgIDProto naively marshalls then unmarshalls proto to convert
// between the format cros inventory expects and the format UFS expects. This
// is dangerous and can break when the protos are out of sync.
func ufsToCrosCfgIDProto(ufsCfgID *ufsdevice.ConfigId) (*device.ConfigId, error) {
	s := proto.MarshalTextString(ufsCfgID)
	var crosCfgID device.ConfigId
	err := proto.UnmarshalText(s, &crosCfgID)

	return &crosCfgID, err
}

// crosToUFSCfgIDProto naively marshalls then unmarshalls proto to convert
// between the format cros inventory expects and the format UFS expects. This
// is dangerous and can break when the protos are out of sync.
func crosToUFSCfgIDProto(crosCfgID *device.ConfigId) (*ufsdevice.ConfigId, error) {
	s := proto.MarshalTextString(crosCfgID)
	var ufsCfgID ufsdevice.ConfigId
	err := proto.UnmarshalText(s, &ufsCfgID)

	return &ufsCfgID, err
}

// crosToUFSDeviceConfigProto naively marshalls then unmarshalls proto to convert
// between the format cros inventory expects and the format UFS expects. This
// is dangerous and can break when the protos are out of sync.
func crosToUFSDeviceConfigProto(crosCfgID *device.Config) (*ufsdevice.Config, error) {
	s := proto.MarshalTextString(crosCfgID)
	var ufsCfgID ufsdevice.Config
	err := proto.UnmarshalText(s, &ufsCfgID)

	return &ufsCfgID, err
}

// mapToSlice converts a map of bools to an array of bools.
func mapToSlice(existsMap map[int32]bool) []bool {
	existsArr := make([]bool, len(existsMap))

	for i := range existsMap {
		existsArr[i] = existsMap[i]
	}

	return existsArr
}
