// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package models

import (
	"fmt"
	"time"

	"go.chromium.org/luci/gae/service/datastore"

	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

// CachedDUTKind is the datastore type for a cached DUT.
const CachedDUTKind = "CachedDUTKind"

// CachedDUTEntity is the datastore type for a cached entity.
type CachedDUTEntity struct {
	_kind string `gae:"$kind,CachedDUTKind"`
	// The hostname or DeviceID are the two fields that are
	// useful for looking up a device.
	Hostname string `gae:"hostname"`
	DeviceID string `gae:"deviceid"`
	// ExpirationTime is the time that the cache entry is no longer valid.
	ExpirationTime time.Time `gae:"expiration_time"`
	// GetDeviceDataResponse is the device data response.
	//
	// We store this field as a proto using the UFS-owned proto definition.
	//
	// Do we want to use JSON instead? This will *not* fail gracefully if we
	// get a message that we can't parse.
	// I want to avoid weird problems in version skew when deploying stuff to prod.
	GetDeviceDataResponse *ufsAPI.GetDeviceDataResponse `gae:"get_device_data_response"`
}

// For better hygiene, and to give us flexibility in the future to read old schemas, we make CachedDUTEntity a PropertyLoadSaver.
var _ datastore.PropertyLoadSaver = &CachedDUTEntity{}

// This interface assertion is more critical. The ID of a CachedDUTEntity is computed from the hostname and the deviceid.
var _ datastore.MetaGetterSetter = &CachedDUTEntity{}

// Silence staticcheck warning about unused field.
var _ = CachedDUTEntity{}._kind

// GetAllMeta returns all the mtea keys. Just use the default implementation, it's fine.
func (entity *CachedDUTEntity) GetAllMeta() datastore.PropertyMap {
	return datastore.GetPLS(entity).GetAllMeta()
}

// SetMeta always returns false. This communicates to the LUCI ORM that our meta keys cannot be changed.
//
// This works better than not-implementing the method for reasons that I don't completely understand and don't really want to get into here.
func (entity *CachedDUTEntity) SetMeta(key string, value any) bool {
	return false
}

// GetMeta gets a meta key. Compute the ID, fall back to the default implementation.
//
// Use the entity and the hostname in order as the ID. This isn't IDeal (get it?) because we're realistically just using one or the other.
func (entity *CachedDUTEntity) GetMeta(key string) (any, bool) {
	if key == "id" {
		return fmt.Sprintf("v1;%s;%s", entity.Hostname, entity.DeviceID), true
	}
	return datastore.GetPLS(entity).GetMeta(key)
}

// Save saves an entity.
func (entity *CachedDUTEntity) Save(withMeta bool) (datastore.PropertyMap, error) {
	return datastore.GetPLS(entity).Save(withMeta)
}

// Load loads an entity.
func (entity *CachedDUTEntity) Load(propertyMap datastore.PropertyMap) error {
	return datastore.GetPLS(entity).Load(propertyMap)
}
