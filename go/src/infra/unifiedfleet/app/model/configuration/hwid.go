// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package configuration

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/cros/hwid"
	ufspb "infra/unifiedfleet/api/v1/models"
	"infra/unifiedfleet/app/util"
)

const cacheAge = time.Hour

// HwidDataKind is the datastore entity kind HwidData.
const HwidDataKind string = "HwidData"

// HwidDataEntity is a datastore entity that tracks a HwidData.
type HwidDataEntity struct {
	_kind    string `gae:"$kind,HwidData"`
	ID       string `gae:"$id"`
	HwidData []byte `gae:",noindex"`
	Updated  time.Time
}

// GetProto returns the unmarshaled HwidData.
func (e *HwidDataEntity) GetProto() (proto.Message, error) {
	p := &ufspb.DutLabel{}
	if err := proto.Unmarshal(e.HwidData, p); err != nil {
		return nil, err
	}
	return p, nil
}

// UpdateHwidData updates HwidData in datastore.
func UpdateHwidData(ctx context.Context, d *ufspb.DutLabel, hwid string) (*HwidDataEntity, error) {
	hwidData, err := proto.Marshal(d)
	if err != nil {
		return nil, errors.Annotate(err, "failed to marshal HwidData %s", d).Err()
	}

	if hwid == "" {
		return nil, status.Errorf(codes.Internal, "Empty hwid")
	}

	entity := &HwidDataEntity{
		ID:       hwid,
		HwidData: hwidData,
		Updated:  time.Now().UTC(),
	}
	if err := datastore.Put(ctx, entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// GetHwidData returns HwidData for the given hwid from datastore.
func GetHwidData(ctx context.Context, hwid string) (*HwidDataEntity, error) {
	entity := &HwidDataEntity{
		ID: hwid,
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

// ParseHwidDataV1 parses an HwidDataEntity into the ufspb.HwidData proto
// containing sku and variant.
func ParseHwidDataV1(ent *HwidDataEntity) (*ufspb.HwidData, error) {
	entData, err := ent.GetProto()
	if err != nil {
		return nil, err
	}

	hwidData, ok := entData.(*ufspb.DutLabel)
	if !ok {
		return nil, errors.Reason("Failed to cast data to DutLabel: %s", entData).Err()
	}

	var data ufspb.HwidData
	for _, l := range hwidData.GetLabels() {
		switch strings.ToLower(l.GetName()) {
		case "sku":
			data.Sku = l.GetValue()
		case "variant":
			data.Variant = l.GetValue()
		}
	}
	return &data, nil
}

// GetHwidDataV1 takes an hwid and returns the Sku and Variant in the form of
// HwidData proto. It will try the following in order:
// 1. Query from datastore. If under an hour old, return data.
// 2. If over an hour old or no data in datastore, attempt to query new data
//    from HWID server.
// 3. If HWID server data available, cache into datastore and return data.
// 4. If server fails, return expired datastore data if present. If not, return
//    nil and error.
func GetHwidDataV1(ctx context.Context, c hwid.ClientInterface, hwid string) (*ufspb.HwidData, error) {
	var hwidEnt *HwidDataEntity
	var hwidEntNew *HwidDataEntity

	hwidEnt, err := GetHwidData(ctx, hwid)
	if err != nil && !util.IsNotFoundError(err) {
		return nil, err
	}

	if hwidEnt == nil {
		hwidEntNew, err = cacheHwidData(ctx, c, hwid)
		if err != nil {
			return nil, err
		}
	} else {
		now := time.Now().UTC()
		lastUpdated := hwidEnt.Updated
		if now.After(lastUpdated.Add(cacheAge)) {
			hwidEntNew, err = cacheHwidData(ctx, c, hwid)
			if err != nil {
				logging.Warningf(ctx, "Error querying from HWID server. Falling back to existing HWID data: %s", err)
			}
		}
	}

	if hwidEntNew != nil {
		hwidEnt = hwidEntNew
	}

	data, err := ParseHwidDataV1(hwidEnt)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// cacheHwidData queries the hwid server with an hwid and stores the results
// into the UFS datastore.
func cacheHwidData(ctx context.Context, c hwid.ClientInterface, hwid string) (*HwidDataEntity, error) {
	newData, err := c.QueryHwid(ctx, hwid)
	if err != nil {
		return nil, err
	}

	resp, err := UpdateHwidData(ctx, newData, hwid)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
