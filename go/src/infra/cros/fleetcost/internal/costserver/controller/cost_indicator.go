// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"math"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"

	"infra/cros/fleetcost/internal/costserver/entities"
	"infra/cros/fleetcost/internal/utils"
)

// GetCostIndicatorValue gets the value of a cost indicator, potentially falling back/
func GetCostIndicatorValue(ctx context.Context, attributes []*IndicatorAttribute, usefallbacks bool) (float64, error) {
	if !usefallbacks {
		return GetCostIndicatorValueDirectly(ctx, attributes[0])
	}
	for _, attribute := range attributes {
		result, err := GetCostIndicatorValueDirectly(ctx, attribute)
		switch {
		case err == nil:
			return result, nil
		case datastore.IsErrNoSuchEntity(err):
			continue
		default:
			return math.NaN(), err
		}

	}
	return math.NaN(), datastore.ErrNoSuchEntity
}

// GetCostIndicatorValueDirectly gets the value of a cost indicator.
func GetCostIndicatorValueDirectly(ctx context.Context, attribute *IndicatorAttribute) (float64, error) {
	entity := attribute.AsEntity()
	if _, err := entities.GetCostIndicatorEntity(ctx, entity); err != nil {
		return 0, errors.Annotate(err, "get cost indicator value").Err()
	}
	return utils.MoneyToFloat(entity.CostIndicator.GetCost()), nil
}
