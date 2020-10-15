// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"regexp"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ufspb "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/model/registration"
)

var locationPathRe = regexp.MustCompile(`location\..*`)
var infoPathRe = regexp.MustCompile(`info\..*`)

// AssetRegistration registers the given asset to the datastore after validation
func AssetRegistration(ctx context.Context, asset *ufspb.Asset) (*ufspb.Asset, error) {
	if err := validateAsset(ctx, asset); err != nil {
		return nil, err
	}
	return registration.CreateAsset(ctx, asset)
}

// UpdateAsset updates the asset record to the datastore after validation
func UpdateAsset(ctx context.Context, asset *ufspb.Asset, mask *field_mask.FieldMask) (*ufspb.Asset, error) {
	var oldAsset *ufspb.Asset
	var err error
	hc := &HistoryClient{}
	f := func(ctx context.Context) error {
		// TODO(anshruth): Support validation of DUT/Labstation/Servo
		// created using this asset. And update them accordingly or fail.
		oldAsset, err = registration.GetAsset(ctx, asset.GetName())
		if err != nil {
			return err
		}
		// updateableAsset will be used to update the asset
		updateableAsset := asset
		if mask != nil && mask.Paths != nil {
			if err = validateAssetUpdateMask(ctx, asset, mask); err != nil {
				return err
			}
			// Construct updateableAsset from mask if given
			updateableAsset = proto.Clone(proto.MessageV1(oldAsset)).(*ufspb.Asset)
			if asset, err = processAssetUpdateMask(asset, updateableAsset, mask); err != nil {
				return err
			}
		} else if err := validateAsset(ctx, updateableAsset); err != nil {
			return err
		}
		_, err = registration.BatchUpdateAssets(ctx, []*ufspb.Asset{updateableAsset})
		if err != nil {
			return err
		}
		hc.LogAssetChanges(oldAsset, updateableAsset)
		return hc.SaveChangeEvents(ctx)
	}
	if err = datastore.RunInTransaction(ctx, f, nil); err != nil {
		return nil, errors.Annotate(err, "UpdateAsset - unable to update asset %s", asset.GetName()).Err()
	}
	return asset, err
}

func validateAsset(ctx context.Context, asset *ufspb.Asset) error {
	if asset.GetLocation() == nil {
		return status.Error(codes.InvalidArgument, "validateAsset - Location unspecified")
	}
	if asset.GetLocation().GetZone() == ufspb.Zone_ZONE_UNSPECIFIED {
		return status.Error(codes.InvalidArgument, "validateAsset - Zone unspecified")
	}
	// Check if the rack exists
	if r := asset.GetLocation().GetRack(); r != "" {
		return ResourceExist(ctx, []*Resource{GetRackResource(r)}, nil)
	}
	return status.Error(codes.InvalidArgument, "validateAsset - Rack unspecified")
}

func validateAssetUpdateMask(ctx context.Context, asset *ufspb.Asset, mask *field_mask.FieldMask) error {
	if mask != nil {
		for _, path := range mask.Paths {
			if locationPathRe.MatchString(path) && asset.GetLocation() == nil {
				return status.Error(codes.InvalidArgument, "validateAssetUpdateMask - Invalid input, no location found")
			}
			if infoPathRe.MatchString(path) && asset.GetInfo() == nil {
				return status.Error(codes.InvalidArgument, "validateAssetUpdateMask - Invalid input, no info found")
			}
			switch path {
			case "name":
				return status.Error(codes.InvalidArgument, "validateAssetUpdateMask - name cannot be updated, delete and create new asset")
			case "info.asset_tag":
				return status.Error(codes.InvalidArgument, "validateAssetUpdateMask - name cannot be updated, delete and create new asset")
			case "update_time":
				return status.Error(codes.InvalidArgument, "validateAssetUpdateMask - Invalid update, cannot update update_time")
			case "location.zone":
				if asset.GetLocation().GetZone() == ufspb.Zone_ZONE_UNSPECIFIED {
					return status.Error(codes.InvalidArgument, "validateAssetUpdateMask - Invalid update, cannot clear zone")
				}
			case "location.rack":
				if err := validateAsset(ctx, asset); err != nil {
					return err
				}
				if asset.GetLocation().GetRack() == "" {
					return status.Error(codes.InvalidArgument, "validateAssetUpdateMask - Invalid update, cannot clear rack")
				}
			}
		}
	}
	return nil
}

func processAssetUpdateMask(updatedAsset, oldAsset *ufspb.Asset, mask *field_mask.FieldMask) (*ufspb.Asset, error) {
	// Add empty asset info both messages to avoid segfaults
	if oldAsset.GetInfo() == nil {
		oldAsset.Info = &ufspb.AssetInfo{}
	}
	if updatedAsset.GetInfo() == nil {
		updatedAsset.Info = &ufspb.AssetInfo{}
	}
	if mask != nil {
		for _, path := range mask.Paths {
			switch path {
			case "type":
				oldAsset.Type = updatedAsset.Type
			case "model":
				oldAsset.Model = updatedAsset.Model
			case "location.aisle":
				oldAsset.Location.Aisle = updatedAsset.Location.Aisle
			case "location.row":
				oldAsset.Location.Row = updatedAsset.Location.Row
			case "location.rack":
				oldAsset.Location.Rack = updatedAsset.Location.Rack
			case "location.rack_number":
				oldAsset.Location.RackNumber = updatedAsset.Location.RackNumber
			case "location.shelf":
				oldAsset.Location.Shelf = updatedAsset.Location.Shelf
			case "location.position":
				oldAsset.Location.Position = updatedAsset.Location.Position
			case "location.barcode_name":
				oldAsset.Location.BarcodeName = updatedAsset.Location.BarcodeName
			case "location.zone":
				oldAsset.Location.Zone = updatedAsset.Location.Zone
			case "info.serial_number":
				oldAsset.Info.SerialNumber = updatedAsset.Info.SerialNumber
			case "info.cost_center":
				oldAsset.Info.CostCenter = updatedAsset.Info.CostCenter
			case "info.google_code_name":
				oldAsset.Info.GoogleCodeName = updatedAsset.Info.GoogleCodeName
			case "info.model":
				oldAsset.Info.Model = updatedAsset.Info.Model
			case "info.build_target":
				oldAsset.Info.BuildTarget = updatedAsset.Info.BuildTarget
			case "info.reference_board":
				oldAsset.Info.ReferenceBoard = updatedAsset.Info.ReferenceBoard
			case "info.ethernet_mac_address":
				oldAsset.Info.EthernetMacAddress = updatedAsset.Info.EthernetMacAddress
			case "info.sku":
				oldAsset.Info.Sku = updatedAsset.Info.Sku
			case "info.phase":
				oldAsset.Info.Phase = updatedAsset.Info.Phase
			}
		}
		return oldAsset, nil
	}
	return nil, status.Error(codes.InvalidArgument, "processAssetUpdateMask - Invalid Input, No mask found")
}
