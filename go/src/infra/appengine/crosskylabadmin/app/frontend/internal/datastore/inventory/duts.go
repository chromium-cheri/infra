// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package inventory

import (
	"context"
	"infra/appengine/crosskylabadmin/app/config"
	"infra/libs/skylab/inventory"
	"time"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/google"
)

const (
	cachedInventoryDutKind = "cachedInventoryDut"
	cacheValidityDuration  = 15 * time.Minute
)

type dutEntity struct {
	_kind      string         `gae:"$kind,cachedInventoryDut"`
	Collection *datastore.Key `gae:"$parent"`
	ID         string         `gae:"$id"`
	Updated    time.Time
	// Data is a serialized inventory.DeviceUnderTest.
	Data []byte `gae:",noindex"`
}

func UpdateDUTs(ctx context.Context, duts []*inventory.DeviceUnderTest) error {
	now := time.Now().UTC()
	es := make([]*dutEntity, 0, len(duts))
	for _, d := range duts {
		data, err := proto.Marshal(d)
		if err != nil {
			return errors.Annotate(err, "update dut with ID %s", d.GetCommon().GetId()).Err()
		}
		es = append(es, &dutEntity{
			ID:      d.GetCommon().GetId(),
			Updated: now,
			Data:    data,
		})
	}
	if err := datastore.Put(ctx, es); err != nil {
		return errors.Annotate(err, "update duts").Err()
	}
	return nil
}

// GetSerializedDUT gets the cached, serialized, inventory.DeviceUnderTest for a DUT.
func GetSerializedDUT(ctx context.Context, id string) ([]byte, error) {
	e := &dutEntity{ID: id}
	err := datastore.Get(ctx, &e)
	if err != nil {
		return nil, errors.Annotate(err, "get dut with ID %s", id).Err()
	}
	if isEntityStale(ctx, e) {
		logging.Infof(ctx, "Found stale dutEntity with ID %s. Purging.", id)
		deleteDUTEntityIgnoringErrors(ctx, e)
		return nil, errors.Annotate(datastore.ErrNoSuchEntity, "get dut with ID %s", id).Err()
	}
	return e.Data, nil
}

func deleteDUTEntityIgnoringErrors(ctx context.Context, e *dutEntity) {
	if err := datastore.Delete(ctx, e); err != nil {
		logging.Warningf(ctx, "failed to delete dutEntity with ID %s: %s", e.ID, err)
	}
}

func isEntityStale(ctx context.Context, e *dutEntity) bool {
	validity := google.DurationFromProto(config.Get(ctx).GetInventory().GetDutInfoCacheValidity())
	now := time.Now().UTC()
	return now.Sub(e.Updated) > validity
}
