// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package datastore contains datastore-related logic.
package datastore

import (
	"context"
	"time"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/chromiumos/infra/proto/go/asset"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
)

// AssetOpResult is for use in Datastore to RPC conversions
type AssetOpResult struct {
	Data      proto.Message
	Entity    *AssetEntity
	Err       error
	Timestamp time.Time
}

func (device *AssetOpResult) logError(e error) {
	device.Err = e
	device.Timestamp = time.Now().UTC()
}

// ToAsset converts AssetOpResult (format used for datastore) to ChopsAsset (RPC format)
func (device *AssetOpResult) ToAsset() *asset.ChopsAsset {
	if device.Data != nil {
		return device.Data.(*asset.ChopsAsset)
	}
	if device.Entity != nil {
		var a asset.ChopsAsset
		device.Entity.toChopsAsset(&a)
		return &a
	}
	return nil
}

// AddAssets creates a new Asset datastore entity
func AddAssets(ctx context.Context, assets []*asset.ChopsAsset) ([]AssetOpResult, error) {
	addResponses := make([]AssetOpResult, len(assets))
	for i, d := range assets {
		addResponses[i].Data = d
	}

	f := func(ctx context.Context) error {
		entities := make([]*AssetEntity, 0, len(assets))

		for i := range addResponses {
			assetToAdd := &addResponses[i]
			id := assetToAdd.Data.(*asset.ChopsAsset).GetId().GetId()
			location := assetToAdd.Data.(*asset.ChopsAsset).GetLocation()
			locationBlob, err := proto.Marshal(location)
			if err != nil {
				assetToAdd.logError(err)
				continue
			}
			assetToAdd.Entity = &AssetEntity{
				ID:       id,
				Building: location.GetBuilding(),
				Location: locationBlob,
			}
			//if sanityCheckForAddingAsset(ctx, asset.Data.(*asset.ChopsAsset).GetID())
			entities = append(entities, assetToAdd.Entity)

		}
		if err := datastore.Put(ctx, entities); err != nil {
			for i, e := range err.(errors.MultiError) {
				// Does go closure work this way?
				addResponses[i].logError(e)
			}
		}
		return nil
	}
	err := datastore.RunInTransaction(ctx, f, nil)
	return addResponses, err
}

// GetAssetsByID returns the asset(s) matching the AssetID
func GetAssetsByID(ctx context.Context, ids []*asset.AssetID) []AssetOpResult {
	queryResults := make([]AssetOpResult, len(ids))
	entities := make([]AssetEntity, len(ids))
	for i, assetID := range ids {
		queryResults[i].Entity = &entities[i]
		entities[i].ID = assetID.GetId()
	}
	if err := datastore.Get(ctx, entities); err != nil {
		for i, e := range err.(errors.MultiError) {
			queryResults[i].logError(e)
		}
	}
	return queryResults
}

// DeleteAsset removes the asset from the database
func DeleteAsset(ctx context.Context, ids []*asset.AssetID) []AssetOpResult {
	deleteAssets := make([]AssetOpResult, len(ids))
	entities := make([]*AssetEntity, len(ids))
	for i, id := range ids {
		entities[i] = &AssetEntity{
			ID: id.GetId(),
		}
		deleteAssets[i].Entity = entities[i]
	}
	if err := datastore.Delete(ctx, entities); err != nil {
		for i, e := range err.(errors.MultiError) {
			deleteAssets[i].logError(e)
		}
	}
	return deleteAssets
}

// UpdateAsset changes the location of the asset

// A query in transaction requires to have Ancestor filter, see
// https://cloud.google.com/appengine/docs/standard/python/datastore/query-restrictions#queries_inside_transactions_must_include_ancestor_filters
func fakeAncestorKey(ctx context.Context) *datastore.Key {
	return datastore.MakeKey(ctx, AssetEntityName, "key")
}

// Helper functions
/*
func assetExists(ctx context.Context, a *asset.ChopsAsset) error {
	id := a.GetId()
	q := []*asset.AssetID{id}
	res := GetAssetsByID(ctx, q)
	if len(res) == 1 && res[0].Err != nil {
		return errors.Reason("failed to add %s due to ID conflict", id.GetId()).Err()
	}
	return nil
}
*/
