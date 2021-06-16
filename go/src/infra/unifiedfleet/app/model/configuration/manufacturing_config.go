// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package configuration

import (
	"context"
	"runtime/debug"
	"time"

	ufsds "infra/unifiedfleet/app/model/datastore"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/chromiumos/infra/proto/go/manufacturing"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

// HwidManufacturingConfigKind is the datastore entity kind HwidManufacturingConfig.
const HwidManufacturingConfigKind string = "HwidManufacturingConfig"

// HwidManufacturingConfigEntity is a datastore entity that tracks a HwidManufacturingConfig.
type HwidManufacturingConfigEntity struct {
	_kind   string `gae:"$kind,HwidManufacturingConfig"`
	ID      string `gae:"$id"`
	Config  []byte `gae:",noindex"`
	Updated time.Time
}

// GetProto returns the unmarshaled HwidManufacturingConfig.
func (e *HwidManufacturingConfigEntity) GetProto() (proto.Message, error) {
	p := &manufacturing.Config{}
	if err := proto.Unmarshal(e.Config, p); err != nil {
		return nil, err
	}
	return p, nil
}

func newHwidManufacturingConfigEntity(ctx context.Context, pm proto.Message) (e ufsds.FleetEntity, err error) {
	defer func() {
		if r := recover(); r != nil {
			logging.Errorf(ctx, "Failed to create HwidManufacturingConfigEntity: %s", r)
			debug.PrintStack()
			err = errors.Reason("Failed to create HwidManufacturingConfigEntity: %s", r).Err()
		}
	}()

	p := pm.(*manufacturing.Config)
	id := p.GetManufacturingId().GetValue()
	if id == "" {
		return nil, errors.Reason("ManufacturingId cannot be empty %s", p).Err()
	}

	config, err := proto.Marshal(p)
	if err != nil {
		return nil, errors.Annotate(err, "failed to marshal HwidManufacturingConfig %s", p).Err()
	}

	return &HwidManufacturingConfigEntity{
		ID:      p.GetManufacturingId().GetValue(),
		Config:  config,
		Updated: time.Now().UTC(),
	}, nil
}

// UpdateHwidManufacturingConfig updates HwidManufacturingConfig in datastore.
func UpdateHwidManufacturingConfig(ctx context.Context, mc *manufacturing.Config) (*manufacturing.Config, error) {
	pm, err := ufsds.PutSingle(ctx, mc, newHwidManufacturingConfigEntity)
	if err != nil {
		return nil, err
	}
	return pm.(*manufacturing.Config), nil
}

// GetHwidManufacturingConfig returns HwidManufacturingConfig for the given hwid
func GetHwidManufacturingConfig(ctx context.Context, id string) (rsp *manufacturing.Config, err error) {
	defer func() {
		if r := recover(); r != nil {
			logging.Errorf(ctx, "Failed to get HwidManufacturingConfigEntity: %s", r)
			debug.PrintStack()
			err = errors.Reason("Failed to get HwidManufacturingConfigEntity: %s", r).Err()
		}
	}()

	mc := &manufacturing.Config{
		ManufacturingId: &manufacturing.ConfigID{
			Value: id,
		},
	}
	pm, err := ufsds.Get(ctx, mc, newHwidManufacturingConfigEntity)
	if err != nil {
		return nil, err
	}
	return pm.(*manufacturing.Config), nil
}
