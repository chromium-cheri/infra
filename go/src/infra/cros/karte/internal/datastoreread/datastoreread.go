// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastoreread

import (
	"context"
	"errors"
	"fmt"

	"go.chromium.org/luci/gae/service/datastore"

	"infra/cros/karte/internal/constants"
	"infra/cros/karte/internal/types"
)

// ActionEntities reads off all action entities from datastore.
func ActionEntities(ctx context.Context, items int32, pageToken string) ([]*types.ActionEntity, error) {
	query := datastore.NewQuery(constants.ActionKind).Limit(items)
	if query == nil {
		return nil, fmt.Errorf("failed to construct query")
	}
	var entities []*types.ActionEntity
	if err := datastore.GetAll(ctx, query, &entities); err != nil {
		return nil, err
	}
	return entities, nil
}

// ObservationEntities reads off all action entities from datastore.
func ObservationEntities(ctx context.Context, items int32, pageToken string) ([]*types.ObservationEntity, error) {
	query := datastore.NewQuery(constants.ObservationKind).Limit(items)
	if query == nil {
		return nil, errors.New("failed to construct query")
	}
	var entities []*types.ObservationEntity
	if err := datastore.GetAll(ctx, query, &entities); err != nil {
		return nil, err
	}
	return entities, nil
}
