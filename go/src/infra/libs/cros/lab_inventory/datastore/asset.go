// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package datastore contains datastore-related logic.
package datastore

import (
	"context"
	"fmt"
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
func AddAssets(ctx context.Context, assets []*asset.ChopsAsset) ([]AssetOpResult, error) {
	addResponses := make([]AssetOpResult, len(assets))
	for i, d := range assets {
		addResponses[i].Data = d
	}

	f := func(ctx context.Context) error {
		entities := make([]*AssetEntity, 0, len(assets))

		for i := range addResponses {
			assetToAdd := &addResponses[i]
			input := assetToAdd.Data.(*asset.ChopsAsset)
			newEntity, err := NewAssetEntity(input, fakeAncestorKey(ctx))
			if err != nil {
				assetToAdd.logError(err)
				continue
			}
			if x, err := assetRecordExists(ctx, newEntity); x {
				if err == nil {
					err = errors.Reason("Asset exists in database").Err()
				}
				assetToAdd.logError(err)
				continue
			}
			assetToAdd.Entity = newEntity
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

// GetAssetsByID returns the asset(s) matching the AssetID
func GetAssetsByID(ctx context.Context, ids []*asset.AssetID) []AssetOpResult {
	queryResults := make([]AssetOpResult, len(ids))
	entities := make([]AssetEntity, len(ids))
	parent := fakeAncestorKey(ctx)
	for i, assetID := range ids {
		queryResults[i].Entity = &entities[i]
		entities[i].ID = assetID.GetId()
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
func DeleteAsset(ctx context.Context, ids []*asset.AssetID) []AssetOpResult {
	deleteAssets := make([]AssetOpResult, len(ids))
	entities := make([]*AssetEntity, len(ids))
	parent := fakeAncestorKey(ctx)
	for i, id := range ids {
		entities[i] = &AssetEntity{
			ID:     id.GetId(),
			Parent: parent,
		}
		// Datastore doesn't throw an error if the record doesn't exist.
		// Check and return err if there is no such asset in the DB.
		if x, err := assetRecordExists(ctx, entities[i]); !x {
			if err == nil {
				err = errors.Reason("Asset not found").Err()
			}
			deleteAssets[i].logError(err)
		}
		deleteAssets[i].Entity = entities[i]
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

// UpdateAsset changes the location of the asset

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
