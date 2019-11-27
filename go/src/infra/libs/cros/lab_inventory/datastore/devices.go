// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package datastore contains datastore-related logic.
package datastore

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/google/uuid"
	"go.chromium.org/chromiumos/infra/proto/go/lab"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"

	"infra/libs/cros/lab_inventory/logger"
)

type deviceEntityIDs []DeviceEntityID

func (d deviceEntityIDs) String() string {
	ids := make([]string, len(d))
	for i, d := range d {
		ids[i] = string(d)
	}
	return strings.Join(ids, ", ")
}

// DeviceResponse is the common response of all device-related datastore functions.
type DeviceResponse struct {
	PassedDevices deviceEntityIDs
	FailedDevices deviceEntityIDs
	Logs          []logger.LogEntry
}

func getHostname(d *lab.ChromeOSDevice) string {
	if d.GetDut() != nil {
		return d.GetDut().GetHostname()
	}
	return d.GetLabstation().GetHostname()
}

func addMissingID(devices []*lab.ChromeOSDevice) {
	// Use uuid as the device ID if asset id is not present.
	for _, d := range devices {
		if d.GetId().GetValue() == "" {
			d.Id.Value = fmt.Sprintf("UUID:%s", uuid.New().String())
		}
	}
}

// AddDevices creates a new Device datastore entity with a unique ID.
// TODO (guocb) check duplications of the input data.
func AddDevices(ctx context.Context, devices []*lab.ChromeOSDevice) (*DeviceResponse, error) {
	logs := make([]logger.LogEntry, 0, len(devices))
	passedDevices := make(deviceEntityIDs, 0, len(devices))
	failedDevices := make(deviceEntityIDs, 0, len(devices))
	updatedTime := time.Now().UTC()

	addMissingID(devices)

	for _, d := range devices {
		devID, err := addDevice(ctx, d, updatedTime)
		if err != nil {
			failedDevices = append(failedDevices, devID)
			logs = append(logs, logger.Log("fail to add host %s: %s", devID, err.Error()))
			continue
		}
		logs = append(logs, logger.Log("successfully add host %s", devID))
		passedDevices = append(passedDevices, devID)
	}
	resp := &DeviceResponse{
		PassedDevices: passedDevices,
		FailedDevices: failedDevices,
		Logs:          logs,
	}
	if len(failedDevices) > 0 {
		return resp, errors.Reason("fail to add devices for %s", failedDevices).Err()
	}
	return resp, nil
}

// A query in transaction requires to have Ancestor filter.
func fakeAcestorKey(ctx context.Context) *datastore.Key {
	return datastore.MakeKey(ctx, DeviceKind, "key")
}

// addDevice creates a new Device datastore entity with a unique ID.
// This function cannot be called in a transaction.
func addDevice(ctx context.Context, d *lab.ChromeOSDevice, updatedTime time.Time) (DeviceEntityID, error) {
	id := d.GetId().GetValue()
	hostname := getHostname(d)
	q := datastore.NewQuery(DeviceKind).Ancestor(fakeAcestorKey(ctx))
	f := func(ctx context.Context) error {
		var devs []*DeviceEntity
		if err := datastore.GetAll(ctx, q.Eq("Hostname", hostname), &devs); err != nil {
			return errors.Annotate(err, "failed to get host by hostname %s", hostname).Err()
		}
		if len(devs) > 0 {
			return errors.Reason("fail to add device id %s as it already exists", id).Err()
		}
		labConfig, err := proto.Marshal(d)
		if err != nil {
			return errors.Annotate(err, "fail to marshal device %s", id).Err()
		}
		newDeviceEntity := DeviceEntity{
			ID:        DeviceEntityID(id),
			Hostname:  hostname,
			LabConfig: labConfig,
			Updated:   updatedTime,
			Parent:    fakeAcestorKey(ctx),
		}
		if err := datastore.Put(ctx, &newDeviceEntity); err != nil {
			return err
		}
		return nil
	}
	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		return DeviceEntityID(id), err
	}
	return DeviceEntityID(id), nil
}
