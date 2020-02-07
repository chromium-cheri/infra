// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package datastore contains datastore-related logic.
package datastore

import (
	"context"
	"fmt"
	"time"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/libs/fleet/protos"
)

// AssetOpResult is for use in Datastore to RPC conversions
type AssetOpResult struct {
	Asset       *fleet.ChopsAsset
	Entity      *AssetEntity
	StateEntity *AssetStateEntity
	Err         error
}

func (device *AssetOpResult) logError(e error) {
	device.Err = e
}

// AssetOpResults is a list of DeviceOpResult.
type AssetOpResults []AssetOpResult

// Passed generates the list of devices passed the operation.
func (rs AssetOpResults) Passed() []AssetOpResult {
	result := make([]AssetOpResult, 0, len(rs))
	for _, r := range rs {
		if r.Err == nil {
			result = append(result, r)
		}
	}
	return result
}

// ToAsset converts AssetOpResult (format used for datastore) to ChopsAsset (RPC format)
func (device *AssetOpResult) ToAsset() *fleet.ChopsAsset {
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
func AddAssets(ctx context.Context, assets []*fleet.ChopsAsset) ([]*AssetOpResult, error) {
	return putAssets(ctx, assets, false)
}

// UpdateAssets changes the location of the asset
func UpdateAssets(ctx context.Context, assets []*fleet.ChopsAsset) ([]*AssetOpResult, error) {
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

// GetAssetStatesByID returns the asset(s) matching the AssetID
func GetAssetStatesByID(ctx context.Context, ids []string) []*AssetOpResult {
	queryResults := make([]*AssetOpResult, len(ids))
	entities := make([]AssetStateEntity, len(ids))
	parent := fakeStateAncestorKey(ctx)
	for i, assetID := range ids {
		res := &AssetOpResult{
			StateEntity: &entities[i],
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
	stateEntities := make([]AssetStateEntity, len(ids))
	parent := fakeAncestorKey(ctx)
	stateParent := fakeStateAncestorKey(ctx)
	for i, id := range ids {
		entities[i].ID = id
		entities[i].Parent = parent
		stateEntities[i].ID = id
		stateEntities[i].Parent = stateParent
		req := &AssetOpResult{
			Entity:      &entities[i],
			StateEntity: &stateEntities[i],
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
	// Ignore state update failures. There should be an audit job to periodically check the data consistency.
	datastore.Delete(ctx, stateEntities)
	return deleteAssets
}

// putAssets is used to insert objects in to the datastore. The function
// datastore.Put performs upsert operation, which is create a new object if the
// key doesn't exist else update the object with the given key. update input to
// putAssets determines if an update of existing object is being performed or
// a new object is being created and return the responses accordingly
func putAssets(ctx context.Context, assets []*fleet.ChopsAsset, update bool) ([]*AssetOpResult, error) {
	addResponses := make([]*AssetOpResult, len(assets))
	f := func(ctx context.Context) error {
		entities := []*AssetEntity{}
		entityResults := make([]*AssetOpResult, 0, len(assets))

		updated := time.Now().UTC()
		for i, a := range assets {
			res := &AssetOpResult{}
			addResponses[i] = res
			newEntity, err := NewAssetEntity(a, fakeAncestorKey(ctx))
			if err != nil {
				res.Asset = a
				res.logError(err)
				continue
			}
			newStateEntity, err := NewAssetStateEntity(a, fleet.State_STATE_ONBOARDING.String(), updated, fakeStateAncestorKey(ctx))
			res.Asset = a
			res.Entity = newEntity
			res.StateEntity = newStateEntity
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
			entityResults = append(entityResults, res)
		}
		if err := datastore.Put(ctx, entities); err != nil {
			for i, e := range err.(errors.MultiError) {
				entityResults[i].logError(e)
			}
		}
		return nil
	}
	err := datastore.RunInTransaction(ctx, f, nil)
	// Update asset state
	// Ignore state update failures. There should be an audit job to periodically check the data consistency.
	stateEntities := make([]*AssetStateEntity, 0)
	for _, r := range addResponses {
		if r.Err == nil {
			stateEntities = append(stateEntities, r.StateEntity)
		}
	}
	if err := datastore.Put(ctx, stateEntities); err != nil {
		logging.Errorf(ctx, "fail to save state: %s", err)
	}
	return addResponses, err
}

// A query in transaction requires to have Ancestor filter, see
// https://cloud.google.com/appengine/docs/standard/python/datastore/query-restrictions#queries_inside_transactions_must_include_ancestor_filters
func fakeAncestorKey(ctx context.Context) *datastore.Key {
	return datastore.MakeKey(ctx, AssetEntityName, "key")
}

func fakeStateAncestorKey(ctx context.Context) *datastore.Key {
	return datastore.MakeKey(ctx, AssetStateEntityName, "key")
}

// Checks if the Asset record exists in the database
func assetRecordExists(ctx context.Context, entity *AssetEntity) (bool, error) {
	res, err := datastore.Exists(ctx, entity)
	if res != nil {
		return res.Get(0), err
	}
	return false, err
}
