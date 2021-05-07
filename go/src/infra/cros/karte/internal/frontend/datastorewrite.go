// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"errors"
	"fmt"

	"go.chromium.org/luci/gae/service/datastore"
)

// PutActionEntities writes action entities to datastore.
func PutActionEntities(ctx context.Context, entities ...*ActionEntity) error {
	return datastore.Put(ctx, entities)
}

// PutObservationEntity writes an observation entity to datastore.
func PutObservationEntity(ctx context.Context, entity *ObservationEntity) error {
	if entity == nil {
		return errors.New("PutObservation: cannot put nil entity")
	}
	return datastore.Put(ctx, entity)
}

// PutObservationEntities writes multiple observation entites to datastore.
func PutObservationEntities(ctx context.Context, entities ...*ActionEntity) error {
	if len(entities) == 0 {
		return fmt.Errorf("PutObservations: cannot put nil entity")
	}
	return datastore.Put(ctx, entities)
}
