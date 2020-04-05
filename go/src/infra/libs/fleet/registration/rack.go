// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registration

import (
	"context"
	"time"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"

	fleetds "infra/libs/fleet/datastore"
	fleet "infra/libs/fleet/protos/go"
)

// RackKind is the datastore entity kind Rack.
const RackKind string = "Rack"

// RackEntity is a datastore entity that tracks Rack.
type RackEntity struct {
	_kind string `gae:"$kind,Rack"`
	ID    string `gae:"$id"`
	// fleet.Rack cannot be directly used as it contains pointer.
	Rack []byte `gae:",noindex"`
	// Should be in UTC timezone.
	Updated time.Time
	Parent  *datastore.Key `gae:"$parent"`
}

// GetProto returns the unmarshaled Rack.
func (e *RackEntity) GetProto() (proto.Message, error) {
	var p fleet.Rack
	if err := proto.Unmarshal(e.Rack, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// GetUpdated returns the updated time of the entity.
func (e *RackEntity) GetUpdated() time.Time {
	return e.Updated
}

func newRackEntity(ctx context.Context, pm proto.Message, updateTime time.Time) (fleetds.FleetEntity, error) {
	p := pm.(*fleet.Rack)
	if p.GetId().GetValue() == "" {
		return nil, errors.Reason("Empty Rack ID").Err()
	}
	rack, err := proto.Marshal(p)
	if err != nil {
		return nil, errors.Annotate(err, "fail to marshal Rack %s", p).Err()
	}
	parent := fleetds.FakeAncestorKey(ctx, RackKind)
	return &RackEntity{
		ID:      p.GetId().GetValue(),
		Rack:    rack,
		Updated: updateTime,
		Parent:  parent,
	}, nil
}

func queryAllRacks(ctx context.Context) ([]fleetds.FleetEntity, error) {
	var entities []*RackEntity
	q := datastore.NewQuery(RackKind).Ancestor(fleetds.FakeAncestorKey(ctx, RackKind))
	if err := datastore.GetAll(ctx, q, &entities); err != nil {
		return nil, err
	}
	fe := make([]fleetds.FleetEntity, len(entities))
	for i, e := range entities {
		fe[i] = e
	}
	return fe, nil
}

// CreateRacks inserts Racks to datastore.
func CreateRacks(ctx context.Context, racks []*fleet.Rack) (*fleetds.OpResults, error) {
	return putRacks(ctx, racks, false)
}

// UpdateRacks updates Racks to datastore.
func UpdateRacks(ctx context.Context, racks []*fleet.Rack) (*fleetds.OpResults, error) {
	return putRacks(ctx, racks, true)
}

// GetRacksByID returns Racks for the given ids from datastore.
func GetRacksByID(ctx context.Context, ids []string) *fleetds.OpResults {
	protos := make([]proto.Message, len(ids))
	for i, id := range ids {
		protos[i] = &fleet.Rack{
			Id: &fleet.RackID{
				Value: id,
			},
		}
	}
	return fleetds.GetByID(ctx, protos, newRackEntity)
}

// GetAllRacks returns all Racks in datastore.
func GetAllRacks(ctx context.Context) (*fleetds.OpResults, error) {
	return fleetds.GetAll(ctx, queryAllRacks)
}

// DeleteRacks returns the deleted Racks
func DeleteRacks(ctx context.Context, ids []string) *fleetds.OpResults {
	protos := make([]proto.Message, len(ids))
	for i, id := range ids {
		protos[i] = &fleet.Rack{
			Id: &fleet.RackID{
				Value: id,
			},
		}
	}
	return fleetds.Delete(ctx, protos, newRackEntity)
}

func putRacks(ctx context.Context, racks []*fleet.Rack, update bool) (*fleetds.OpResults, error) {
	protos := make([]proto.Message, len(racks))
	for i, p := range racks {
		protos[i] = p
	}
	return fleetds.Insert(ctx, protos, newRackEntity, update)
}
