// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package datastore contains datastore-related logic.
package datastore

import (
	"context"
	"fmt"
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/google/uuid"
	"go.chromium.org/chromiumos/infra/proto/go/lab"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
)

// UUIDPrefix is the prefix we used to identify the system generated ID.
const UUIDPrefix = "UUID"

func getHostname(d *lab.ChromeOSDevice) string {
	if d.GetDut() != nil {
		return d.GetDut().GetHostname()
	}
	return d.GetLabstation().GetHostname()
}

// A query in transaction requires to have Ancestor filter, see
// https://cloud.google.com/appengine/docs/standard/python/datastore/query-restrictions#queries_inside_transactions_must_include_ancestor_filters
func fakeAcestorKey(ctx context.Context) *datastore.Key {
	return datastore.MakeKey(ctx, DeviceKind, "key")
}

func addMissingID(devices []*lab.ChromeOSDevice) {
	// Use uuid as the device ID if asset id is not present.
	for _, d := range devices {
		if d.GetId().GetValue() == "" {
			d.Id.Value = fmt.Sprintf("%s:%s", UUIDPrefix, uuid.New().String())
		}
	}
}

// AddDevices creates a new Device datastore entity with a unique ID.
func AddDevices(ctx context.Context, devices []*lab.ChromeOSDevice) (*DeviceOpResults, error) {
	updatedTime := time.Now().UTC()

	addMissingID(devices)

	addingResults := make([]DeviceOpResult, len(devices))
	for i, d := range devices {
		addingResults[i].Device = d
	}

	f := func(ctx context.Context) error {
		q := datastore.NewQuery(DeviceKind).Ancestor(fakeAcestorKey(ctx))
		entities := make([]*DeviceEntity, 0, len(devices))
		entityAddress := map[int]*DeviceOpResult{}
		// Don't use the value returned by `range`. It's a copied value,
		// instead of a reference.
		for i := range addingResults {
			devToAdd := &addingResults[i]
			devToAdd.sanityCheck(ctx, q)
			if devToAdd.Err != nil {
				continue
			}
			hostname := getHostname(devToAdd.Device)
			id := devToAdd.Device.GetId().GetValue()

			labConfig, err := proto.Marshal(devToAdd.Device)
			if err != nil {
				devToAdd.logError(errors.Annotate(err, fmt.Sprintf("fail to marshal device <%s:%s>", hostname, id), err).Err())
				continue
			}
			devToAdd.Entity = DeviceEntity{
				ID:        DeviceEntityID(id),
				Hostname:  hostname,
				Updated:   updatedTime,
				LabConfig: labConfig,
				Parent:    fakeAcestorKey(ctx),
			}

			entities = append(entities, &(devToAdd.Entity))
			entityAddress[len(entities)-1] = devToAdd
		}
		if err := datastore.Put(ctx, entities); err != nil {
			for i, e := range err.(errors.MultiError) {
				if e == nil {
					continue
				}
				entityAddress[i].logError(e)
			}
		}
		return nil
	}
	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		return (*DeviceOpResults)(&addingResults), err
	}
	return (*DeviceOpResults)(&addingResults), nil
}
