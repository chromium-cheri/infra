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

// ManufacturingConfigKind is the datastore entity kind ManufacturingConfig.
const ManufacturingConfigKind string = "ManufacturingConfig"

// ManufacturingConfigEntity is a datastore entity that tracks a ManufacturingConfig.
type ManufacturingConfigEntity struct {
	_kind   string `gae:"$kind,ManufacturingConfig"`
	ID      string `gae:"$id"`
	Config  []byte `gae:",noindex"`
	Updated time.Time
}

// GetProto returns the unmarshaled ManufacturingConfig.
func (e *ManufacturingConfigEntity) GetProto() (proto.Message, error) {
	p := &manufacturing.Config{}
	if err := proto.Unmarshal(e.Config, p); err != nil {
		return nil, err
	}
	return p, nil
}

func newManufacturingConfigEntity(ctx context.Context, pm proto.Message) (e ufsds.FleetEntity, err error) {
	defer func() {
		if r := recover(); r != nil {
			logging.Errorf(ctx, "Failed to create ManufacturingConfigEntity: %s", r)
			debug.PrintStack()
			err = errors.Reason("Failed to create ManufacturingConfigEntity: %s", r).Err()
		}
	}()

	p := pm.(*manufacturing.Config)
	id := p.GetManufacturingId().GetValue()
	if id == "" {
		return nil, errors.Reason("ManufacturingId cannot be empty %s", p).Err()
	}

	config, err := proto.Marshal(p)
	if err != nil {
		return nil, errors.Annotate(err, "failed to marshal ManufacturingConfig %s", p).Err()
	}

	return &ManufacturingConfigEntity{
		ID:      p.GetManufacturingId().GetValue(),
		Config:  config,
		Updated: time.Now().UTC(),
	}, nil
}

// UpdateManufacturingConfig updates ManufacturingConfig in datastore.
func UpdateManufacturingConfig(ctx context.Context, mc *manufacturing.Config) (*manufacturing.Config, error) {
	pm, err := ufsds.PutSingle(ctx, mc, newManufacturingConfigEntity)
	if err != nil {
		return nil, err
	}
	return pm.(*manufacturing.Config), nil
}

// GetManufacturingConfig returns ManufacturingConfig for the given hwid
func GetManufacturingConfig(ctx context.Context, id string) (rsp *manufacturing.Config, err error) {
	defer func() {
		if r := recover(); r != nil {
			logging.Errorf(ctx, "Failed to get ManufacturingConfigEntity: %s", r)
			debug.PrintStack()
			err = errors.Reason("Failed to get ManufacturingConfigEntity: %s", r).Err()
		}
	}()

	mc := &manufacturing.Config{
		ManufacturingId: &manufacturing.ConfigID{
			Value: id,
		},
	}
	pm, err := ufsds.Get(ctx, mc, newManufacturingConfigEntity)
	if err != nil {
		return nil, err
	}
	return pm.(*manufacturing.Config), nil
}
