// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"errors"
	"time"

	"infra/cros/fleetcost/internal/costserver/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"

	"go.chromium.org/luci/gae/service/datastore"
)

// GetCachedDUTByHostname gets a cached DUT by its hostname.
func GetCachedDUTByHostname(ctx context.Context, hostname string) (*ufsAPI.GetDeviceDataResponse, error) {
	// TODO(gregorynisbet): Add logic to disregard cache entries that are too old.
	query := datastore.NewQuery(models.CachedDUTKind).Eq("hostname", hostname).Limit(1)

	var output *models.CachedDUTEntity
	if err := datastore.Run(ctx, query, func(entity *models.CachedDUTEntity) {
		output = entity
	}); err != nil {
		return nil, err
	}
	if output == nil {
		return nil, errors.New("no such entity")
	}
	return output.GetDeviceDataResponse, nil
}

// PutCachedDUTByHostname puts a cached DUT by its hostname
func PutCachedDUTByHostname(ctx context.Context, hostname string, response *ufsAPI.GetDeviceDataResponse) error {
	entity := &models.CachedDUTEntity{
		Hostname: hostname,
		DeviceID: "",
		// Do not hard-code the expiration time
		ExpirationTime:        time.Now().Add(2 * time.Hour).UTC(),
		GetDeviceDataResponse: response,
	}
	if err := datastore.Put(ctx, entity); err != nil {
		return err
	}
	return nil
}
