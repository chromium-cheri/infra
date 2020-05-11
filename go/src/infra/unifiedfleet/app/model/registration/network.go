// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registration

import (
	"context"
	fleet "infra/unifiedfleet/api/v1/proto"
	fleetds "infra/unifiedfleet/app/model/datastore"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// NicKind is the datastore entity kind Nic.
const NicKind string = "Nic"

// NicEntity is a datastore entity that tracks .
type NicEntity struct {
	_kind string `gae:"$kind,Nic"`
	ID    string `gae:"$id"`
	// fleet.Nic cannot be directly used as it contains pointer (timestamp).
	Nic []byte `gae:",noindex"`
}

// GetProto returns the unmarshaled KVM.
func (e *NicEntity) GetProto() (proto.Message, error) {
	var p fleet.Nic
	if err := proto.Unmarshal(e.Nic, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

func newNicEntity(ctx context.Context, pm proto.Message) (fleetds.FleetEntity, error) {
	p := pm.(*fleet.Nic)
	if p.GetName() == "" {
		return nil, errors.Reason("Empty Nic ID").Err()
	}
	nic, err := proto.Marshal(p)
	if err != nil {
		return nil, errors.Annotate(err, "fail to marshal KVM %s", p).Err()
	}
	return &NicEntity{
		ID:  p.GetName(),
		Nic: nic,
	}, nil
}

// BatchUpdateNics updates nics in datastore.
//
// This is a non-atomic operation and doesn't check if the object already exists before
// update. Recommended to be used in transaction.
func BatchUpdateNics(ctx context.Context, nics []*fleet.Nic) ([]*fleet.Nic, error) {
	return putAllNics(ctx, nics, true)
}

func putAllNics(ctx context.Context, nics []*fleet.Nic, update bool) ([]*fleet.Nic, error) {
	protos := make([]proto.Message, len(nics))
	updateTime := ptypes.TimestampNow()
	for i, nic := range nics {
		nic.UpdateTime = updateTime
		protos[i] = nic
	}
	_, err := fleetds.PutAll(ctx, protos, newNicEntity, update)
	if err == nil {
		return nics, err
	}
	return nil, err
}

// GetNics query's Nic Entity in the datastore
//
// If keysOnly is true, then only key field is populated in returned kvms
func GetNics(ctx context.Context, propertyName, id string, keysOnly bool) ([]*fleet.Nic, error) {
	q := datastore.NewQuery(NicKind).KeysOnly(keysOnly)
	var entities []*NicEntity
	if propertyName != "" {
		q = q.Eq(propertyName, id)
	}
	if err := datastore.GetAll(ctx, q, &entities); err != nil {
		logging.Errorf(ctx, "Failed to query from datastore: %s", err)
		return nil, status.Errorf(codes.Internal, fleetds.InternalError)
	}
	nics := make([]*fleet.Nic, 0)
	for _, entity := range entities {
		if keysOnly {
			nic := &fleet.Nic{
				Name: entity.ID,
			}
			nics = append(nics, nic)
		} else {
			pm, perr := entity.GetProto()
			if perr != nil {
				logging.Errorf(ctx, "Failed to unmarshal proto: %s", perr)
				continue
			}
			nics = append(nics, pm.(*fleet.Nic))
		}
	}
	return nics, nil
}

// GetNicsByID query's Nic Entity in the datastore
func GetNicsByID(ctx context.Context, ids []string) ([]*fleet.Nic, error) {
	entities := make([]NicEntity, len(ids))
	for i, id := range ids {
		entities[i].ID = id
	}
	if err := datastore.Get(ctx, entities); err != nil {
		logging.Errorf(ctx, "Failed to query nics by ID: %s", err)
		return nil, status.Errorf(codes.Internal, fleetds.InternalError)
	}
	nics := make([]*fleet.Nic, 0)
	for _, entity := range entities {
		pm, perr := entity.GetProto()
		if perr != nil {
			logging.Errorf(ctx, "Failed to unmarshal proto: %s", perr)
			continue
		}
		nics = append(nics, pm.(*fleet.Nic))
	}
	return nics, nil
}

// ImportNics creates or updates a batch of machines in datastore
func ImportNics(ctx context.Context, nics []*fleet.Nic) (*fleetds.OpResults, error) {
	protos := make([]proto.Message, len(nics))
	utime := ptypes.TimestampNow()
	for i, m := range nics {
		m.UpdateTime = utime
		protos[i] = m
	}
	return fleetds.Insert(ctx, protos, newNicEntity, true, true)
}
