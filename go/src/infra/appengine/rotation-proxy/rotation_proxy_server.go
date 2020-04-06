// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	timestamp "github.com/golang/protobuf/ptypes/timestamp"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/logging"
	rpb "infra/appengine/rotation-proxy/proto"
)

// Rotation is used to store rpb.Rotation in Datastore.
type Rotation struct {
	Name    string          `gae:"$id"`
}


// Shift is used to store rpb.Shift in Datastore.
type Shift struct {
	ID 					int64 									`gae:"$id"`
	Rotation   	*datastore.Key 					`gae:"$parent"`
	Oncalls 		[]rpb.OncallPerson
	StartTime		timestamp.Timestamp
	EndTime			timestamp.Timestamp
}

// RotationProxyServer implements the proto service RotationProxyService.
type RotationProxyServer struct{}

// BatchGetRotations returns rotation information for a request.
func (rps *RotationProxyServer) BatchGetRotations(ctx context.Context, request *rpb.BatchGetRotationsRequest) (*rpb.BatchGetRotationsResponse, error) {
	logging.Infof(ctx, "Batch Get Rotations")
	return &rpb.BatchGetRotationsResponse{}, nil
}

// BatchUpdateRotations updates rotation information in Rotation Proxy.
func (rps *RotationProxyServer) BatchUpdateRotations(ctx context.Context, request *rpb.BatchUpdateRotationsRequest) (*rpb.BatchUpdateRotationsResponse, error) {
	logging.Infof(ctx, "Batch Update Rotations")
	for _, req := range request.Requests {
		rotation := req.Rotation
		logging.Infof(ctx, "Updating rotation %s", rotation.Name)

		// Delete current shifts for the rotations
		if err := rps.deleteAllShifts(ctx, rotation.Name); err != nil {
			logging.Errorf(ctx, "Got error when deleting shifts: %v", err)
		}

		// Add the rotation in
		rot := &Rotation {
			Name: rotation.Name,
		}
		if err := datastore.Put(ctx, rot); err != nil {
			logging.Errorf(ctx, "%v", err)
		}

		for _, shift := range rotation.Shifts {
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

			sh := &Shift {
				Rotation: datastore.MakeKey(ctx, "Rotation", rotation.Name),
				Oncalls: oncalls,
				StartTime: startTime,
				EndTime: endTime,
			}
			if err := datastore.Put(ctx, sh); err != nil {
				logging.Errorf(ctx, "%v", err)
			}
		}
	}
	return &rpb.BatchUpdateRotationsResponse{}, nil
}

func (rps *RotationProxyServer) deleteAllShifts(ctx context.Context, rotationName string) error {
	q := datastore.NewQuery("Shift").Ancestor(datastore.MakeKey(ctx, "Rotation", rotationName))
	shifts := []*Shift{}
	if err := datastore.GetAll(ctx, q, &shifts); err != nil {
			return err
	}
	logging.Infof(ctx, "There are %d shifts to be deleted", len(shifts))
	if err := datastore.Delete(ctx, shifts); err != nil {
		return err
	}
	return nil
}
