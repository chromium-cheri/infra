// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastorewrite

import (
	"context"
	"errors"
	"fmt"

	"go.chromium.org/luci/gae/service/datastore"

	"infra/cros/karte/internal/types"
)

// PutActionEntity writes an action entity to datastore
func PutActionEntity(ctx context.Context, entity *types.ActionEntity) error {
	if entity == nil {
		return errors.New("PutActionEntity: cannot put nil entity")
	}
	return datastore.Put(ctx, entity)
}

// PutActionEntities writes multiple action entities to datastore.
func PutActionEntities(ctx context.Context, entities ...*types.ActionEntity) error {
	if len(entities) == 0 {
		return fmt.Errorf("PutActionEntities: refusing to put zero entities")
	}
	return datastore.Put(ctx, entities)
}
