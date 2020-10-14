// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"

	ufspb "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/model/registration"
)

// AssetRegistration registers the given asset to the datastore after validation
func AssetRegistration(ctx context.Context, asset *ufspb.Asset) (*ufspb.Asset, error) {
	hc := &HistoryClient{}
	var err error
	f := func(ctx context.Context) error {
		if err := validateAsset(ctx, asset); err != nil {
			return err
		}
		_, err := registration.BatchUpdateAssets(ctx, []*ufspb.Asset{asset})
		if err != nil {
			return err
		}
		hc.LogAssetChanges(nil, asset)
		return hc.SaveChangeEvents(ctx)
	}
	if err = datastore.RunInTransaction(ctx, f, nil); err != nil {
		return nil, errors.Annotate(err, "AddAsset - unable to update asset %s", asset.GetName()).Err()
	}
	return asset, err
}

// UpdateAsset updates the asset record to the datastore after validation
func UpdateAsset(ctx context.Context, asset *ufspb.Asset) (*ufspb.Asset, error) {
	var oldAsset *ufspb.Asset
	var err error
	hc := &HistoryClient{}
	if err = validateAsset(ctx, asset); err != nil {
		return nil, errors.Annotate(err, "UpdateAsset - bad input %s", asset.GetName()).Err()
	}
	f := func(ctx context.Context) error {
		// TODO(anshruth): Support validation of DUT/Labstation/Servo
		// created using this asset. And update them accordingly or fail.
		oldAsset, err = registration.GetAsset(ctx, asset.GetName())
		if err != nil {
			return err
		}
		_, err = registration.BatchUpdateAssets(ctx, []*ufspb.Asset{asset})
		if err != nil {
			return err
		}
		hc.LogAssetChanges(oldAsset, asset)
		return hc.SaveChangeEvents(ctx)
	}
	if err = datastore.RunInTransaction(ctx, f, nil); err != nil {
		return nil, errors.Annotate(err, "UpdateAsset - unable to update asset %s", asset.GetName()).Err()
	}
	return asset, err
}

// GetAsset returns asset for the given name from datastore
func GetAsset(ctx context.Context, name string) (*ufspb.Asset, error) {
	var asset *ufspb.Asset
	var err error
	f := func(ctx context.Context) error {
		asset, err = registration.GetAsset(ctx, name)
		return err
	}
	if err = datastore.RunInTransaction(ctx, f, nil); err != nil {
		return nil, errors.Annotate(err, "GetAsset - unable to get asset %s", name).Err()
	}
	return asset, nil
}

// ListAssets lists the assets
func ListAssets(ctx context.Context, pageSize int32, pageToken, filter string, keysOnly bool) ([]*ufspb.Asset, string, error) {
	var filterMap map[string][]interface{}
	var err error
	if filter != "" {
		filterMap, err = getFilterMap(filter, getAssetIndexedFieldName)
		if err != nil {
			return nil, "", errors.Annotate(err, "ListAssets - failed to read filter for listing assets").Err()
		}
	}
	filterMap = resetZoneFilter(filterMap)
	return registration.ListAssets(ctx, pageSize, pageToken, filterMap, keysOnly)
}

// getAssetIndexedFieldName returns the same string as the mapping is 1:1
func getAssetIndexedFieldName(name string) (string, error) {
	return name, nil
}

func validateAsset(ctx context.Context, asset *ufspb.Asset) error {
	// Check if the rack exists
	if r := asset.GetLocation().GetRack(); r != "" {
		return ResourceExist(ctx, []*Resource{GetRackResource(r)}, nil)
	}
	return errors.Reason("Invalid rack").Err()
}
