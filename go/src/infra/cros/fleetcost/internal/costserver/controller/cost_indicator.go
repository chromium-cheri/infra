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

func normalizeToHourlyCost(ent *entities.CostIndicatorEntity, forgiveMissingEntries bool) (float64, error) {
	if ent == nil {
		if forgiveMissingEntries {
			return 0, nil
		}
		return 0, errors.New("entity cannot be nil")
	}
	const dayToHour = 1.0 / 24.0
	const monthToHour = 1.0 / float64(30*24)
	const yearToHour = 1.0 / float64(365*24)
	cadence := ent.CostIndicator.GetCostCadence()
	rawCost := utils.MoneyToFloat(ent.CostIndicator.GetCost())
	switch cadence {
	case fleetcostpb.CostCadence_COST_CADENCE_UNKNOWN:
		return 0, errors.New("unkown cost cadence")
	case fleetcostpb.CostCadence_COST_CADENCE_ONE_TIME:
		return utils.SafeDivide(rawCost, ent.AmortizationInYears*24*365)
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

func getAmortizedCostIndicatorValue(ctx context.Context, attribute *indicatorAttribute, usefallbacks bool, forgiveMissingEntries bool) (float64, error) {
	ent, err := getCostIndicatorValue(ctx, attribute, usefallbacks, forgiveMissingEntries)
	if err != nil {
		return 0, err
	}
	v, err := normalizeToHourlyCost(ent, forgiveMissingEntries)
	if err != nil {
		return 0, err
	}
	return v, nil
}

// GetCostIndicatorValue gets the value of a cost indicator, potentially falling back.
//
// GetCostIndicatorValue normalizes all values to hourly.
func getCostIndicatorValue(ctx context.Context, attribute *indicatorAttribute, usefallbacks bool, forgiveMissingEntries bool) (*entities.CostIndicatorEntity, error) {
	if !usefallbacks {
		ent, err := getCostIndicatorValueDirectly(ctx, attribute)
		if err != nil {
			return nil, errors.Annotate(err, "error looking up %q", attribute.ErrorHint).Err()
		}
		return ent, nil
	}
	sequence, err := getIndicatorFallbacks(attribute)
	if err != nil {
		return nil, errors.Annotate(err, "error looking up %q", attribute.ErrorHint).Err()
	}
	for _, attribute := range sequence {
		ent, err := getCostIndicatorValueDirectly(ctx, attribute)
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

// getCostIndicatorValueDirectly gets the value of a cost indicator.
func getCostIndicatorValueDirectly(ctx context.Context, attribute *indicatorAttribute) (*entities.CostIndicatorEntity, error) {
	entity := attribute.asEntity()
	if _, err := entities.GetCostIndicatorEntity(ctx, entity); err != nil {
		return nil, errors.Annotate(err, "get cost indicator value").Err()
	}
	return entity, nil
}

// getIndicatorFallbacks takes an indicatorAttribute and returns the list of fallback indicator attributes.
func getIndicatorFallbacks(attribute *indicatorAttribute) ([]*indicatorAttribute, error) {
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

	var output []*indicatorAttribute

	// TODO(gregorynisbet): rework this logic so that it isn't hardcoded.
	if sku != "" {
		output = append(output, newIndicatorAttribute(typ, board, model, sku, location))
	}
	if sku != "" && !hasLocationAll {
		output = append(output, newIndicatorAttribute(typ, board, model, sku, fleetcostpb.Location_LOCATION_ALL))
	}
	if model != "" {
		output = append(output, newIndicatorAttribute(typ, board, model, "", location))
	}
	if model != "" && !hasLocationAll {
		output = append(output, newIndicatorAttribute(typ, board, model, "", fleetcostpb.Location_LOCATION_ALL))
	}
	if board != "" {
		output = append(output, newIndicatorAttribute(typ, board, "", "", location))
	}
	if board != "" && !hasLocationAll {
		output = append(output, newIndicatorAttribute(typ, board, "", "", fleetcostpb.Location_LOCATION_ALL))
	}
	if typ != fleetcostpb.IndicatorType_INDICATOR_TYPE_UNKNOWN {
		output = append(output, newIndicatorAttribute(typ, "", "", "", location))
	}
	if typ != fleetcostpb.IndicatorType_INDICATOR_TYPE_UNKNOWN && !hasLocationAll {
		output = append(output, newIndicatorAttribute(typ, "", "", "", fleetcostpb.Location_LOCATION_ALL))
	}

	return output, nil
}
