// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ufspb "infra/unifiedfleet/api/v1/models"
)

// OwnershipDataKind is the datastore entity kind OwnershipData.
const OwnershipDataKind string = "OwnershipData"

// OwnershipDataEntity is a datastore entity that tracks a OwnershipData.
type OwnershipDataEntity struct {
	_kind            string `gae:"$kind,Ownership"`
	Name             string `gae:"$id"`
	PoolName         string `gae:"poolName"`
	SwarmingInstance string `gae:"swarmingInstance"`
	SecurityLevel    string `gae:"securityLevel"`
	MibaRealm        string `gae:"mibaRealm"`
	Customer         string `gae:"customer"`
}

// PutOwnershipData adds a bot name and its corresponding ownership in the datastore.
func PutOwnershipData(ctx context.Context, ownership *ufspb.OwnershipData, name string) (*OwnershipDataEntity, error) {
	if name == "" {
		return nil, status.Errorf(codes.Internal, "Empty bot name")
	}
	entity := &OwnershipDataEntity{
		Name:             name,
		PoolName:         ownership.GetPoolName(),
		SwarmingInstance: ownership.GetSwarmingInstance(),
		SecurityLevel:    ownership.GetSecurityLevel(),
		MibaRealm:        ownership.GetMibaRealm(),
		Customer:         ownership.GetCustomer(),
	}
	if err := datastore.Put(ctx, entity); err != nil {
		logging.Errorf(ctx, "Failed to put ownership in datastore : %s - %s", name, err)
		return nil, err
	}
	return entity, nil
}

// GetOwnershipData returns OwnershipData for the given bot name from datastore.
func GetOwnershipData(ctx context.Context, name string) (*OwnershipDataEntity, error) {
	entity := &OwnershipDataEntity{
		Name: name,
	}
	if err := datastore.Get(ctx, entity); err != nil {
		if datastore.IsErrNoSuchEntity(err) {
			errorMsg := fmt.Sprintf("Entity not found %+v", entity)
			return nil, status.Errorf(codes.NotFound, errorMsg)
		}
		return nil, err
	}
	return entity, nil
}
