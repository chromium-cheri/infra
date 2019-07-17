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
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/chromiumos/infra/proto/go/lab"

	"infra/appengine/cros-inventory/app/client/logger"
)

// DeviceResponse is the common response of all device-related datastore functions.
type DeviceResponse struct {
	SuccessfulUpdates []DeviceID
	FailedUpdates     []DeviceID
	Logs              []logger.LogEntry
}

// AddDevices creates a new Device datastore entity with a unique ID.
func AddDevices(ctx context.Context, duts []*lab.DeviceUnderTest) (*DeviceResponse, error) {
	return addDevices(ctx, duts, IDGenerator)
}

func addDevices(ctx context.Context, duts []*lab.DeviceUnderTest, generator func(string) string) (*DeviceResponse, error) {
	logs := make([]logger.LogEntry, 0, len(duts))
	successfulUpdates := make([]DeviceID, 0, len(duts))
	failedUpdates := make([]DeviceID, 0, len(duts))
	updated := time.Now().UTC()
	for _, d := range duts {
		did, err := addDevice(ctx, d, updated, generator)
		if err != nil {
			failedUpdates = append(failedUpdates, did)
			logs = append(logs, logger.Log(fmt.Sprintf("fail to add host %s: %s", did, err.Error())))
			continue
		}
		logs = append(logs, logger.Log(fmt.Sprintf("successfully add host %s", did)))
		successfulUpdates = append(successfulUpdates, did)
	}
	resp := &DeviceResponse{
		SuccessfulUpdates: successfulUpdates,
		FailedUpdates:     failedUpdates,
		Logs:              logs,
	}
	if len(failedUpdates) > 0 {
		return resp, errors.Reason("fail to add devices for %s", deviceIDGroupMsg(failedUpdates)).Err()
	}
	return resp, nil
}

// addDevice creates a new Device datastore entity with a unique ID.
// This function cannot be called in a transaction.
func addDevice(ctx context.Context, d *lab.DeviceUnderTest, updated time.Time, generator func(string) string) (DeviceID, error) {
	hostname := d.GetDeviceIdentifiers().GetHostname()
	id := generator(hostname)
	f := func(ctx context.Context) error {
		key := datastore.MakeKey(ctx, DeviceKind, id)
		res, err := datastore.Exists(ctx, key)
		if err != nil {
			return errors.Annotate(err, "fail to check if device id %s exists", id).Err()
		}
		if res.Any() {
			fmt.Println("return error")
			return errors.Reason("fail to add device id %s as it already exists", id).Err()
		}
		labConfig, err := proto.Marshal(d)
		if err != nil {
			return errors.Annotate(err, "fail to marshal device %s", id).Err()
		}
		newd := Device{
			ID:        DeviceID(id),
			Hostname:  hostname,
			LabConfig: labConfig,
			Updated:   updated,
		}
		if err := datastore.Put(ctx, &newd); err != nil {
			return err
		}
		return nil
	}
	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		return DeviceID(id), err
	}
	return DeviceID(id), nil
}

// GetDevicesByID get device datastore entities by IDs.
func GetDevicesByID(ctx context.Context, dutIDs []string) ([]*Device, error) {
	ds := make([]*Device, 0, len(dutIDs))
	for _, id := range dutIDs {
		ds = append(ds, &Device{ID: DeviceID(id)})
	}
	if err := datastore.Get(ctx, ds); err != nil {
		return nil, err
	}
	return ds, nil
}

// GetDevicesByHostname get device datastore entities by IDs.
func GetDevicesByHostname(ctx context.Context, hostnames []string) ([]*Device, *DeviceResponse, error) {
	logs := make([]logger.LogEntry, 0, len(hostnames))
	successfulUpdates := make([]DeviceID, 0, len(hostnames))
	failedHostnames := make([]string, 0, len(hostnames))
	ds := make([]*Device, 0, len(hostnames))
	for _, h := range hostnames {
		d, err := getDeviceByHostname(ctx, h)
		if err != nil {
			failedHostnames = append(failedHostnames, h)
			logs = append(logs, logger.Log(fmt.Sprintf("fail to get host %s: %s", h, err.Error())))
			continue
		}
		ds = append(ds, d[0])
		successfulUpdates = append(successfulUpdates, d[0].ID)
		logs = append(logs, logger.Log(fmt.Sprintf("successfully get host via hostname %s", h)))
	}
	resp := &DeviceResponse{
		SuccessfulUpdates: successfulUpdates,
		FailedUpdates:     nil,
		Logs:              logs,
	}
	if len(failedHostnames) > 0 {
		return ds, resp, errors.Reason("fail to get devices for hostnames %s", strGroupMsg(failedHostnames)).Err()
	}
	return ds, resp, nil
}

func getDeviceByHostname(ctx context.Context, h string) ([]*Device, error) {
	q := datastore.NewQuery(DeviceKind)
	q = q.Eq("Hostname", h)
	var es []*Device
	if err := datastore.GetAll(ctx, q, &es); err != nil {
		return nil, errors.Annotate(err, "fail to get host by hostname %s", h).Err()
	}
	if len(es) < 1 {
		return es, errors.Reason("no host is found via hostname %s: %s", h, datastore.ErrNoSuchEntity.Error()).Err()
	}
	if len(es) > 1 {
		ids := make([]string, 0, len(es))
		for _, e := range es {
			ids = append(ids, string(e.ID))
		}
		return es, errors.Reason("multiple hosts with hostname %s: %s", h, strGroupMsg(ids)).Err()
	}
	return es, nil
}

// DeleteDevices deletes a Device datastore entity with a unique ID or hostname.
func DeleteDevices(ctx context.Context, duts []*Device) (*DeviceResponse, error) {
	logs := make([]logger.LogEntry, 0, len(duts))
	successfulUpdates := make([]DeviceID, 0, len(duts))
	failedUpdates := make([]DeviceID, 0, len(duts))
	for _, d := range duts {
		err := deleteDevice(ctx, d)
		if err != nil {
			failedUpdates = append(failedUpdates, d.ID)
			logs = append(logs, logger.Log(fmt.Sprintf("fail to delete host %s: %s", d.ID, err.Error())))
			continue
		}
		logs = append(logs, logger.Log(fmt.Sprintf("successfully delete host %s", d.ID)))
		successfulUpdates = append(successfulUpdates, d.ID)
	}
	resp := &DeviceResponse{
		SuccessfulUpdates: successfulUpdates,
		FailedUpdates:     failedUpdates,
		Logs:              logs,
	}
	if len(failedUpdates) > 0 {
		return resp, errors.Reason("fail to delete devices %s", deviceIDGroupMsg(failedUpdates)).Err()
	}
	return resp, nil
}

func deleteDevice(ctx context.Context, d *Device) error {
	if err := datastore.Delete(ctx, d); err != nil {
		return errors.Annotate(err, " delete device %v", d.ID).Err()
	}
	return nil
}

// UpdateDevices update Device datastore entities with given data.
// It requires user to first get device entities based on hostname, then update them. So that
// existing data is not wiped during update.
func UpdateDevices(ctx context.Context, duts []*Device) (*DeviceResponse, error) {
	logs := make([]logger.LogEntry, 0, len(duts))
	successfulUpdates := make([]DeviceID, 0, len(duts))
	failedUpdates := make([]DeviceID, 0, len(duts))
	for _, d := range duts {
		if err := datastore.Put(ctx, d); err != nil {
			failedUpdates = append(failedUpdates, d.ID)
			logs = append(logs, logger.Log(fmt.Sprintf("fail to update host %s: %s", d.ID, err.Error())))
			continue
		}
		logs = append(logs, logger.Log(fmt.Sprintf("successfully update host %s", d.ID)))
		successfulUpdates = append(successfulUpdates, d.ID)
	}
	resp := &DeviceResponse{
		SuccessfulUpdates: successfulUpdates,
		FailedUpdates:     failedUpdates,
		Logs:              logs,
	}
	if len(failedUpdates) > 0 {
		return resp, errors.Reason("fail to update devices %s", deviceIDGroupMsg(failedUpdates)).Err()
	}
	return resp, nil
}

// AddOrUpdateDevices add or update devices based on given lab configs.
func AddOrUpdateDevices(ctx context.Context, duts []*lab.DeviceUnderTest) (*DeviceResponse, error) {
	failedHostnames := make([]string, 0, len(duts))
	updated := time.Now().UTC()

	newDuts := make([]*lab.DeviceUnderTest, 0, len(duts))
	updatedDuts := make([]*Device, 0, len(duts))
	for _, d := range duts {
		h := d.GetDeviceIdentifiers().GetHostname()
		ds, err := getDeviceByHostname(ctx, h)
		if err != nil {
			if ds != nil && len(ds) == 0 {
				newDuts = append(newDuts, d)
			} else {
				logging.Infof(ctx, "fail to get device via hostname %s", h)
				failedHostnames = append(failedHostnames, h)
			}
			continue
		}
		lc, err := proto.Marshal(d)
		ds[0].LabConfig = lc
		ds[0].Updated = updated
		updatedDuts = append(updatedDuts, ds[0])
	}
	respA, err := addDevices(ctx, newDuts, IDGenerator)
	respU, err := UpdateDevices(ctx, updatedDuts)
	return mergeDeviceResponse(respA, respU), err
}

func strGroupMsg(s []string) string {
	return strings.Join(s, ", ")
}

func deviceIDGroupMsg(dids []DeviceID) string {
	s := make([]string, 0, len(dids))
	for _, id := range dids {
		s = append(s, string(id))
	}
	return strings.Join(s, ", ")
}

func mergeDeviceResponse(dr1 *DeviceResponse, dr2 *DeviceResponse) *DeviceResponse {
	fu := make([]DeviceID, 0, len(dr1.SuccessfulUpdates)+len(dr2.SuccessfulUpdates))
	su := make([]DeviceID, 0, len(dr1.FailedUpdates)+len(dr1.SuccessfulUpdates))
	for _, d := range dr1.SuccessfulUpdates {
		fu = append(fu, d)
	}
	for _, d := range dr2.SuccessfulUpdates {
		fu = append(fu, d)
	}
	for _, d := range dr1.FailedUpdates {
		su = append(su, d)
	}
	for _, d := range dr2.FailedUpdates {
		su = append(su, d)
	}
	return &DeviceResponse{
		SuccessfulUpdates: fu,
		FailedUpdates:     su,
		Logs:              logger.Merge([][]logger.LogEntry{dr1.Logs, dr2.Logs}),
	}
}
