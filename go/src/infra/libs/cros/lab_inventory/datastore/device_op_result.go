// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastore

import (
	"context"
	"strings"
	"time"

	"go.chromium.org/chromiumos/infra/proto/go/lab"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"

	"infra/libs/cros/lab_inventory/utils"
)

// DeviceOpResult is the common response of all device-related datastore
// functions.
type DeviceOpResult struct {
	Device    *lab.ChromeOSDevice
	Entity    DeviceEntity
	Err       error
	Timestamp time.Time
}

func (d *DeviceOpResult) sanityCheck(ctx context.Context, q *datastore.Query) {
	id := d.Device.GetId().GetValue()
	hostname := utils.GetHostname(d.Device)
	var devs []*DeviceEntity
	if err := datastore.GetAll(ctx, q.Eq("Hostname", hostname), &devs); err != nil {
		d.logError(errors.Annotate(err, "failed to get host by hostname %s", hostname).Err())
		return
	}
	if len(devs) > 0 {
		d.logError(errors.Reason("fail to add device <%s:%s> due to hostname confliction", hostname, id).Err())
		return
	}
	newEntity := DeviceEntity{
		ID:     DeviceEntityID(id),
		Parent: fakeAcestorKey(ctx),
	}
	if !strings.HasPrefix(id, UUIDPrefix) {
		if err := datastore.Get(ctx, &newEntity); err != datastore.ErrNoSuchEntity {
			d.logError(errors.Reason("failed to add device %s due to ID conflication", newEntity).Err())
			return
		}
	}
}

func (d *DeviceOpResult) logError(err error) {
	d.Err = err
	d.Timestamp = time.Now().UTC()
}

// DeviceOpResults is a list of DeviceOpResult.
type DeviceOpResults []DeviceOpResult

func (rs DeviceOpResults) filter(f func(*DeviceOpResult) bool) []DeviceOpResult {
	result := make([]DeviceOpResult, 0, len(rs))
	for _, r := range rs {
		if f(&r) {
			result = append(result, r)
		}
	}
	return result
}

// Passed generates the list of devices passed the operation.
func (rs DeviceOpResults) Passed() []DeviceOpResult {
	return rs.filter(func(result *DeviceOpResult) bool {
		return result.Err == nil
	})
}

// Failed generates the list of devices failed the operation.
func (rs DeviceOpResults) Failed() []DeviceOpResult {
	return rs.filter(func(result *DeviceOpResult) bool {
		return result.Err != nil
	})
}
