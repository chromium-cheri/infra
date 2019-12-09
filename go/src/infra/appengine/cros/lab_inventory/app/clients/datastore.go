// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package clients interacts with different external clients.
package clients

import (
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/google/uuid"
	"golang.org/x/net/context"

	"go.chromium.org/chromiumos/infra/proto/go/lab"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"

	bqapi "infra/appengine/cros/lab_inventory/api/bigquery"
)

// CachedDeviceBqKind is the datastore entity kind for cached device entities to bigquery.
const CachedDeviceBqKind string = "CachedBqDevice"

// CachedDeviceBqData contains the cached device entities which get updated recently and will be exported to bigquery later.
type CachedDeviceBqData struct {
	_kind         string `gae:"$kind,CachedBqDevice"`
	ID            string `gae:"$id"`
	updateResults []byte `gae:",noindex"`
	updated       time.Time
	batched       bool
}

// InsertCacheDeviceBqData inserts the passed updated entities to datastore for caching purpose.
func InsertCacheDeviceBqData(ctx context.Context, devices []*lab.ChromeOSDevice, batched bool) (*CachedDeviceBqData, error) {
	crosDevices := &bqapi.ChromeOSDevices{
		Devices: devices,
	}
	updateResults, err := proto.Marshal(crosDevices)
	if err != nil {
		return nil, errors.Annotate(err, "insert cache bq data").Err()
	}
	bqdata := &CachedDeviceBqData{
		ID:            uuid.New().String(),
		updateResults: updateResults,
		updated:       time.Now(),
		batched:       batched,
	}
	if err := datastore.Put(ctx, bqdata); err != nil {
		return nil, errors.Annotate(err, "insert cache bq data").Err()
	}
	return bqdata, nil
}
