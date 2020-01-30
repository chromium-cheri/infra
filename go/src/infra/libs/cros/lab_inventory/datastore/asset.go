// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package datastore contains datastore-related logic.
package datastore

import (
	"context"
	"fmt"

	"go.chromium.org/chromiumos/infra/proto/go/asset"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
)

// AssetOpResult is for use in Datastore to RPC conversions
type AssetOpResult struct {
	Asset  *asset.ChopsAsset
	Entity *AssetEntity
	Err    error
}

func (device *AssetOpResult) logError(e error) {
	device.Err = e
}

// ToAsset converts AssetOpResult (format used for datastore) to ChopsAsset (RPC format)
func (device *AssetOpResult) ToAsset() *asset.ChopsAsset {
	if device.Entity != nil {
		a, err := device.Entity.ToChopsAsset()
		if err == nil {
			return a
		}
		fmt.Println(err.Error())
		return a
	}
	return nil
}

// AddAssets creates a new Asset datastore entity
func AddAssets(ctx context.Context, assets []*asset.ChopsAsset) ([]*AssetOpResult, error) {
	return putAssets(ctx, assets, false)
}

// UpdateAssets changes the location of the asset
func UpdateAssets(ctx context.Context, assets []*asset.ChopsAsset) ([]*AssetOpResult, error) {
	return putAssets(ctx, assets, true)
}

// GetAssetsByID returns the asset(s) matching the AssetID
func GetAssetsByID(ctx context.Context, ids []string) []*AssetOpResult {
	queryResults := make([]*AssetOpResult, len(ids))
	entities := make([]AssetEntity, len(ids))
	parent := fakeAncestorKey(ctx)
	for i, assetID := range ids {
		res := &AssetOpResult{
			Entity: &entities[i],
		}
		queryResults[i] = res
		entities[i].ID = assetID
		entities[i].Parent = parent
	}
	if err := datastore.Get(ctx, entities); err != nil {
		if len(ids) > 1 {
			for i, e := range err.(errors.MultiError) {
				queryResults[i].logError(e)
			}
		} else {
			queryResults[0].logError(err)
		}
	}
	return queryResults
}

// DeleteAsset removes the asset from the database
func DeleteAsset(ctx context.Context, ids []string) []*AssetOpResult {
	deleteAssets := make([]*AssetOpResult, len(ids))
	entities := make([]AssetEntity, len(ids))
	parent := fakeAncestorKey(ctx)
	for i, id := range ids {
		entities[i].ID = id
		entities[i].Parent = parent
		req := &AssetOpResult{
			Entity: &entities[i],
		}
		deleteAssets[i] = req
		// Datastore doesn't throw an error if the record doesn't exist.
		// Check and return err if there is no such asset in the DB.
		if x, err := assetRecordExists(ctx, &entities[i]); !x {
			if err == nil {
				err = errors.Reason("Asset not found").Err()
			}
			deleteAssets[i].logError(err)
		}
	}
	if err := datastore.Delete(ctx, entities); err != nil {
		for i, e := range err.(errors.MultiError) {
			if e != nil {
				deleteAssets[i].logError(e)
			}
		}
	}
	return deleteAssets
}

// putAssets is used to insert objects in to the datastore. The function
// datastore.Put performs upsert operation, which is create a new object if the
// key doesn't exist else update the object with the given key. update input to
// putAssets determines if an update of existing object is being performed or
// a new object is being created and return the responses accordingly
func putAssets(ctx context.Context, assets []*asset.ChopsAsset, update bool) ([]*AssetOpResult, error) {
	addResponses := make([]*AssetOpResult, len(assets))
	f := func(ctx context.Context) error {
		entities := []*AssetEntity{}

		for i, a := range assets {
			res := &AssetOpResult{}
			addResponses[i] = res
			newEntity, err := NewAssetEntity(a, fakeAncestorKey(ctx))
			if err != nil {
				res.Asset = a
				res.logError(err)
				continue
			}
			res.Asset = a
			res.Entity = newEntity
			x, err := assetRecordExists(ctx, newEntity)
			if update && !x {
				// Updating Asset, If no such asset exists
				// return an error
				if err == nil {
					err = errors.Reason("No such asset in the database").Err()
				}
				res.logError(err)
				continue
			} else if !update && x {
				// Adding Asset, If asset exists return an error
				if err == nil {
					err = errors.Reason("Asset exists in the database").Err()
				}

				res.logError(err)
				continue
			}
			entities = append(entities, newEntity)
		}
		if err := datastore.Put(ctx, entities); err != nil {
			for i, e := range err.(errors.MultiError) {
				addResponses[i].logError(e)
			}
		}
		return nil
	}
	err := datastore.RunInTransaction(ctx, f, nil)
	return addResponses, err
}

// A query in transaction requires to have Ancestor filter, see
// https://cloud.google.com/appengine/docs/standard/python/datastore/query-restrictions#queries_inside_transactions_must_include_ancestor_filters
func fakeAncestorKey(ctx context.Context) *datastore.Key {
	return datastore.MakeKey(ctx, AssetEntityName, "key")
}

// Checks if the Asset record exists in the database
func assetRecordExists(ctx context.Context, entity *AssetEntity) (bool, error) {
	res, err := datastore.Exists(ctx, entity)
	if res != nil {
		return res.Get(0), err
	}
	return false, err
}
