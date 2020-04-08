// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package datastore takes care of datastore operations for RotationProxy
package datastore

import (
	"context"

	timestamp "github.com/golang/protobuf/ptypes/timestamp"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	rpb "infra/appengine/rotation-proxy/proto"
)

// Rotation is used to store rpb.Rotation in Datastore.
type Rotation struct {
	Name string `gae:"$id"`
}

// Shift is used to store rpb.Shift in Datastore.
type Shift struct {
	ID        int64          `gae:"$id"`
	Rotation  *datastore.Key `gae:"$parent"`
	Oncalls   []rpb.OncallPerson
	StartTime timestamp.Timestamp
	EndTime   timestamp.Timestamp
}

// AddOrUpdateRotation creates or updates a rotation in datastore
func AddOrUpdateRotation(ctx context.Context, rotation *rpb.Rotation) error {
	// Add the rotation in
	rot := &Rotation{
		Name: rotation.Name,
	}
	if err := datastore.Put(ctx, rot); err != nil {
		return errors.Annotate(err, "Could not create rotation %s", rotation.Name).Err()
	}

	// Delete current shifts for the rotations
	if err := deleteAllShiftsForRotation(ctx, rotation.Name); err != nil {
		return err
	}

	for _, shift := range rotation.Shifts {
		if err := addShiftForRotation(ctx, rotation.Name, shift); err != nil {
			return err
		}
	}
	return nil
}

func deleteAllShiftsForRotation(ctx context.Context, rotationName string) error {
	logging.Infof(ctx, "Deleting all shifts for rotation %s", rotationName)
	q := datastore.NewQuery("Shift").Ancestor(datastore.MakeKey(ctx, "Rotation", rotationName))
	shifts := []*Shift{}
	if err := datastore.GetAll(ctx, q, &shifts); err != nil {
		return errors.Annotate(err, "Could not get current shifts for rotation %s", rotationName).Err()
	}
	logging.Infof(ctx, "There are %d shifts to be deleted", len(shifts))

	if err := datastore.Delete(ctx, shifts); err != nil {
		return errors.Annotate(err, "Could not delete current shifts for rotation %s", rotationName).Err()
	}
	return nil
}

func addShiftForRotation(ctx context.Context, rotationName string, shift *rpb.Shift) error {
	var oncalls []rpb.OncallPerson
	for _, oc := range shift.Oncalls {
		oncalls = append(oncalls, *oc)
	}

	var startTime timestamp.Timestamp
	if shift.StartTime != nil {
		startTime = *shift.StartTime
	}

	var endTime timestamp.Timestamp
	if shift.EndTime != nil {
		endTime = *shift.EndTime
	}

	sh := &Shift{
		Rotation:  datastore.MakeKey(ctx, "Rotation", rotationName),
		Oncalls:   oncalls,
		StartTime: startTime,
		EndTime:   endTime,
	}
	if err := datastore.Put(ctx, sh); err != nil {
		return errors.Annotate(err, "Could not add shift for rotation %s", rotationName).Err()
	}
	return nil
}
