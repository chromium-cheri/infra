// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"

	fleetcostpb "infra/cros/fleetcost/api/models"
	"infra/cros/fleetcost/internal/costserver/entities"
	"infra/cros/fleetcost/internal/utils"
)

func normalizeToHourlyCost(ent *entities.CostIndicatorEntity, amortizationTimeInYears float64, forgiveMissingEntries bool) (float64, error) {
	if forgiveMissingEntries {
		if ent == nil {
			return 0, nil
		}
	}
	const dayToHour = 1.0 / 24.0
	const monthToHour = 1.0 / float64(30*24)
	const yearToHour = 1.0 / float64(365*24)
	if ent.Quantity {
		return ent.NumericValue, nil
	}
	cadence := ent.CostIndicator.GetCostCadence()
	rawCost := utils.MoneyToFloat(ent.CostIndicator.GetCost())
	switch cadence {
	case fleetcostpb.CostCadence_COST_CADENCE_UNKNOWN:
		return 0, errors.New("unkown cost cadence")
	case fleetcostpb.CostCadence_COST_CADENCE_ONE_TIME:
		return utils.MustDivide(rawCost, amortizationTimeInYears*24*365), nil
	case fleetcostpb.CostCadence_COST_CADENCE_ANNUALLY:
		return rawCost * yearToHour, nil
	case fleetcostpb.CostCadence_COST_CADENCE_MONTHLY:
		return rawCost * monthToHour, nil
	case fleetcostpb.CostCadence_COST_CADENCE_DAILY:
		return rawCost * dayToHour, nil
	case fleetcostpb.CostCadence_COST_CADENCE_HOURLY:
		return rawCost, nil
	}
	return 0, fmt.Errorf("tag not handled yet: %s", cadence.String())
}

func GetAmortizedCostIndicatorValue(ctx context.Context, attribute *IndicatorAttribute, usefallbacks bool, forgiveMissingEntries bool, amortizationTimeInYears float64) (float64, error) {
	ent, err := GetCostIndicatorValue(ctx, attribute, usefallbacks, forgiveMissingEntries)
	if err != nil {
		return 0, err
	}
	v, err := normalizeToHourlyCost(ent, amortizationTimeInYears, forgiveMissingEntries)
	if err != nil {
		return 0, err
	}
	return v, nil
}

// GetCostIndicatorValue gets the value of a cost indicator, potentially falling back.
//
// GetCostIndicatorValue normalizes all values to hourly.
func GetCostIndicatorValue(ctx context.Context, attribute *IndicatorAttribute, usefallbacks bool, forgiveMissingEntries bool) (*entities.CostIndicatorEntity, error) {
	if !usefallbacks {
		ent, err := GetCostIndicatorValueDirectly(ctx, attribute)
		if err != nil {
			return nil, errors.Annotate(err, "error looking up %q", attribute.ErrorHint).Err()
		}
		return ent, nil
	}
	sequence, err := GetIndicatorFallbacks(attribute)
	if err != nil {
		return nil, errors.Annotate(err, "error looking up %q", attribute.ErrorHint).Err()
	}
	for _, attribute := range sequence {
		ent, err := GetCostIndicatorValueDirectly(ctx, attribute)
		switch {
		case err == nil:
			return ent, nil
		case datastore.IsErrNoSuchEntity(err):
			continue
		default:
			return nil, errors.Annotate(err, "error looking up %q", attribute.ErrorHint).Err()
		}
	}

	if forgiveMissingEntries {
		logging.Debugf(ctx, "forgiving missing attribute: %q", attribute.FriendlyString())
		return nil, nil
	}

	return nil, errors.Annotate(datastore.ErrNoSuchEntity, "error looking up %q", attribute.ErrorHint).Err()
}

// GetCostIndicatorValueDirectly gets the value of a cost indicator.
func GetCostIndicatorValueDirectly(ctx context.Context, attribute *IndicatorAttribute) (*entities.CostIndicatorEntity, error) {
	entity := attribute.AsEntity()
	if _, err := entities.GetCostIndicatorEntity(ctx, entity); err != nil {
		return nil, errors.Annotate(err, "get cost indicator value").Err()
	}
	return entity, nil
}

// GetIndicatorFallbacks takes an indicatorAttribute and returns the list of fallback indicator attributes.
func GetIndicatorFallbacks(attribute *IndicatorAttribute) ([]*IndicatorAttribute, error) {
	typ := attribute.IndicatorType
	board := attribute.Board
	model := attribute.Model
	sku := attribute.Sku
	location := attribute.Location

	if location == fleetcostpb.Location_LOCATION_UNKNOWN {
		return nil, errors.New("location cannot be unknown")
	}
	if typ == fleetcostpb.IndicatorType_INDICATOR_TYPE_UNKNOWN {
		return nil, errors.New("type cannot be unknown")
	}

	hasLocationAll := location == fleetcostpb.Location_LOCATION_ALL

	var output []*IndicatorAttribute

	// TODO(gregorynisbet): rework this logic so that it isn't hardcoded.
	if sku != "" {
		output = append(output, NewIndicatorAttribute(typ, board, model, sku, location))
	}
	if sku != "" && !hasLocationAll {
		output = append(output, NewIndicatorAttribute(typ, board, model, sku, fleetcostpb.Location_LOCATION_ALL))
	}
	if model != "" {
		output = append(output, NewIndicatorAttribute(typ, board, model, "", location))
	}
	if model != "" && !hasLocationAll {
		output = append(output, NewIndicatorAttribute(typ, board, model, "", fleetcostpb.Location_LOCATION_ALL))
	}
	if board != "" {
		output = append(output, NewIndicatorAttribute(typ, board, "", "", location))
	}
	if board != "" && !hasLocationAll {
		output = append(output, NewIndicatorAttribute(typ, board, "", "", fleetcostpb.Location_LOCATION_ALL))
	}
	if typ != fleetcostpb.IndicatorType_INDICATOR_TYPE_UNKNOWN {
		output = append(output, NewIndicatorAttribute(typ, "", "", "", location))
	}
	if typ != fleetcostpb.IndicatorType_INDICATOR_TYPE_UNKNOWN && !hasLocationAll {
		output = append(output, NewIndicatorAttribute(typ, "", "", "", fleetcostpb.Location_LOCATION_ALL))
	}

	return output, nil
}
