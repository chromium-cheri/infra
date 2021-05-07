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

// ActionEntities reads off all action entities from datastore.
func ActionEntities(ctx context.Context, items int32, pageToken string) ([]*ActionEntity, error) {
	query := datastore.NewQuery(ActionKind).Limit(items)
	if query == nil {
		return nil, fmt.Errorf("failed to construct query")
	}
	var entities []*ActionEntity
	if err := datastore.GetAll(ctx, query, &entities); err != nil {
		return nil, err
	}
	return entities, nil
}

// ObservationEntities reads off all action entities from datastore.
func ObservationEntities(ctx context.Context, items int32, pageToken string) ([]*ObservationEntity, error) {
	query := datastore.NewQuery(ObservationKind).Limit(items)
	if query == nil {
		return nil, errors.New("failed to construct query")
	}
	var entities []*ObservationEntity
	if err := datastore.GetAll(ctx, query, &entities); err != nil {
		return nil, err
	}
	return entities, nil
}
