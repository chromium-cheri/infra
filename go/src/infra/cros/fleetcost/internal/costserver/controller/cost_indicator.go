// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"errors"

	"go.chromium.org/luci/gae/service/datastore"

	fleetcostpb "infra/cros/fleetcost/api"
	"infra/cros/fleetcost/internal/costserver/maskutils"
	"infra/cros/fleetcost/internal/costserver/models"
)

// PutCostIndicator puts a cost indicator into the database.
func PutCostIndicator(ctx context.Context, costIndicator *models.CostIndicatorEntity) error {
	if costIndicator == nil {
		return errors.New("costIndicator cannot be nil")
	}
	return datastore.Put(ctx, costIndicator)
}

// GetCostIndicator extracts a cost indicator from the database.
func GetCostIndicator(ctx context.Context, costIndicator *models.CostIndicatorEntity) (*models.CostIndicatorEntity, error) {
	if err := datastore.Get(ctx, costIndicator); err != nil {
		return nil, err
	}
	return costIndicator, nil
}

// ListCostIndicators lists the cost indicators in the database, up to a limit (not yet implemented).
func ListCostIndicators(ctx context.Context, limit int) ([]*fleetcostpb.CostIndicator, error) {
	var out []*fleetcostpb.CostIndicator
	query := datastore.NewQuery(models.CostIndicatorKind)
	if err := datastore.Run(ctx, query, func(entity *models.CostIndicatorEntity) {
		out = append(out, entity.CostIndicator)
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateCostIndicator extracts a cost indicator from the database.
func UpdateCostIndicator(ctx context.Context, costIndicator *models.CostIndicatorEntity, fields []string) (*models.CostIndicatorEntity, error) {
	oldCostIndicator := costIndicator.Clone()
	newCostIndicator := costIndicator
	if err := datastore.Get(ctx, oldCostIndicator); err != nil {
		return nil, err
	}
	maskutils.UpdateCostIndicatorProto(oldCostIndicator.CostIndicator, newCostIndicator.CostIndicator, fields)
	if err := datastore.Put(ctx, oldCostIndicator); err != nil {
		return nil, err
	}
	return oldCostIndicator, nil
}
