// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"sort"

	ptypes "github.com/golang/protobuf/ptypes"
	"go.chromium.org/gae/service/datastore"
	rpb "infra/appengine/rotation-proxy/proto"
)

var timestampNow = ptypes.TimestampNow

// Rotation is used to store rpb.Rotation in Datastore.
type Rotation struct {
	Name  string       `gae:"$id"`
	Proto rpb.Rotation `gae:"proto,noindex"`
}

// RotationProxyServer implements the proto service RotationProxyService.
type RotationProxyServer struct{}

// BatchGetRotations returns rotation information for a request.
func (rps *RotationProxyServer) BatchGetRotations(ctx context.Context, request *rpb.BatchGetRotationsRequest) (*rpb.BatchGetRotationsResponse, error) {
	rotations := make([]*Rotation, len(request.Names))
	for i, rotationName := range request.Names {
		rotations[i] = &Rotation{
			Name: rotationName,
		}
	}
	err := datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		return datastore.Get(ctx, rotations)
	}, nil)
	if err != nil {
		return nil, err
	}

	for _, rotation := range rotations {
		processShiftsForRotation(&rotation.Proto)
	}

	// Compose the response
	rots := make([]*rpb.Rotation, len(rotations))
	for i, rotation := range rotations {
		rots[i] = &rotation.Proto
	}
	return &rpb.BatchGetRotationsResponse{
		Rotations: rots,
	}, nil
}

// BatchUpdateRotations updates rotation information in Rotation Proxy.
func (rps *RotationProxyServer) BatchUpdateRotations(ctx context.Context, request *rpb.BatchUpdateRotationsRequest) (*rpb.BatchUpdateRotationsResponse, error) {
	entities := make([]*Rotation, len(request.Requests))
	for i, req := range request.Requests {
		entities[i] = &Rotation{
			Name:  req.Rotation.Name,
			Proto: *req.Rotation,
		}
	}
	err := datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		return datastore.Put(ctx, entities)
	}, nil)
	if err != nil {
		return nil, err
	}

	// Construct the response
	var rotations []*rpb.Rotation
	for _, req := range request.Requests {
		rotations = append(rotations, req.Rotation)
	}
	return &rpb.BatchUpdateRotationsResponse{
		Rotations: rotations,
	}, nil
}

// processShiftsForRotation filters out past shifts and sort shifts based on start time.
func processShiftsForRotation(rotation *rpb.Rotation) {
	shifts := []*rpb.Shift{}
	now := timestampNow()
	for _, shift := range rotation.Shifts {
		if shift.EndTime.Seconds < now.Seconds {
			continue
		}
		shifts = append(shifts, shift)
	}
	rotation.Shifts = shifts

	sort.Slice(rotation.Shifts, func(i, j int) bool {
		return rotation.Shifts[i].StartTime.Seconds < rotation.Shifts[j].StartTime.Seconds
	})
}
