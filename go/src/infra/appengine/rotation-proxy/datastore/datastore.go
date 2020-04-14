// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package datastore takes care of datastore operations for RotationProxy
package datastore

import (
	"context"

	// timestamp "github.com/golang/protobuf/ptypes/timestamp"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	// "go.chromium.org/luci/common/logging"
	rpb "infra/appengine/rotation-proxy/proto"
)

// Rotation is used to store rpb.Rotation in Datastore.
type Rotation struct {
	Name  string       `gae:"$id"`
	Proto rpb.Rotation `gae:"proto,noindex"`
}

// AddOrUpdateRotation creates or updates a rotation in datastore
func AddOrUpdateRotation(ctx context.Context, rotation *rpb.Rotation) error {
	if transaction := datastore.CurrentTransaction(ctx); transaction == nil {
		return errors.New("addOrUpdateRotation must be run in a transaction")
	}
	rot := &Rotation{
		Name:  rotation.Name,
		Proto: *rotation,
	}
	if err := datastore.Put(ctx, rot); err != nil {
		return errors.Annotate(err, "could not create or update rotation %q", rotation.Name).Err()
	}
	return nil
}
