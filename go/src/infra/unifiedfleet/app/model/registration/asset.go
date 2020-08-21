// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registration

import(
	"context"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/errors"

	ufsds "infra/unifiedfleet/app/model/datastore"
	ufspb "infra/unifiedfleet/api/v1/proto"
)

const AssetKind string = "Asset"

// AssetEntity is a datastore entity that tracks Assets
type AssetEntity struct {
	_kind string `gae:"$kind,Asset"`
	Name string `gae:"$id"`
	Zone string `gae:"zone"`
	Type string `gae:"type"`
	Model string `gae:"model"`
	Asset []byte `gae:",noindex"` // Marshalled Asset proto
}

// GetProto returns unmarshalled Asset.
func (a *AssetEntity) GetProto() (proto.Message, error) {
	var p ufspb.Asset
	if err:= proto.Unmarshal(a.Asset, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// newAssetEntity creates a new asset entity object from proto message.
func newAssetEntity(ctx context.Context, pm proto.Message) (ufsds.FleetEntity, error) {
	a := pm.(*ufspb.Asset)
	if a.GetName() == "" {
		return nil, errors.Reason("Empty Asset ID").Err()
	}
	asset, err := proto.Marshal(a)
	if err != nil {
		return nil, errors.Annotate(err, "Failed to marshal asset %s", a).Err()
	}
	return &AssetEntity{
		Name: a.GetName(),
		Zone: a.GetLocation().GetZone().String(),
		Type: a.GetType(),
		Model: a.GetModel(),
		Asset: asset,
	}, nil
}

// GetAsset returns asset corresponding to the name.
func GetAsset(ctx context.Context, name string) (*ufspb.Asset, error) {
	pm, err := ufsds.Get(ctx, &ufspb.Asset{Name: name}, newAssetEntity)
	if err != nil {
		return nil, err
	}
	return pm.(*ufspb.Machine), err
}

// DeleteAsset deletes the asset corresponding to id from datastore.
func DeleteAsset(ctx context.Context, id string) error {
	return ufsds.Delete(ctx, &ufspb.Asset{Name: name}, newAssetEntity)
}

// CreateAsset creates an asset record in the datastore using the given asset proto.
func CreateAsset(ctx context.Context, asset *ufspb.Asset) (*ufspb.Asset, error) {
	asset.UpdateTime = ptypes.TimestampNow()
	pm, err := ufsds.Put(ctx, asset, newAssetEntity, false)
	if err != nil {
		return nil, err
	}
	return pm.(*ufspb.Asset), nil
}

// UpdateAsset updates the asset to the given asset proto.
func UpdateAsset(ctx context.Context, asset *ufspb.Asset) (*ufspb.Asset, error) {
	asset.UpdateTime = ptypes.TimestampNow()
	pm, err := ufsds.Put(ctx, asset, newAssetEntity, true)
	if err != nil {
		return nil, err
	}
	return pm.(*ufspb.Asset), nil
}

// ListAssets
// QueryAssetsByProperty
