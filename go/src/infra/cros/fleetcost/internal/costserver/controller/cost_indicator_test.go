// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller_test

import (
	"context"
	"testing"

	"google.golang.org/genproto/googleapis/type/money"

	models "infra/cros/fleetcost/api/models"
	"infra/cros/fleetcost/internal/costserver"
	"infra/cros/fleetcost/internal/costserver/controller"
	"infra/cros/fleetcost/internal/costserver/testsupport"
)

// TestGetCostIndicatorValue is a simple smoke test that checks whether we can get a cost indicator.
func TestGetCostIndicatorValue(t *testing.T) {
	t.Parallel()

	tf := testsupport.NewFixture(context.Background(), t)
	costserver.MustCreateCostIndicator(tf.Ctx, tf.Frontend, &models.CostIndicator{
		Type:     models.IndicatorType_INDICATOR_TYPE_POWER,
		Location: models.Location_LOCATION_ALL,
		Cost: &money.Money{
			CurrencyCode: "USD",
			Units:        47,
		},
	})

	cost, err := controller.GetCostIndicatorValue(tf.Ctx, []*controller.IndicatorAttribute{
		{
			IndicatorType: models.IndicatorType_INDICATOR_TYPE_POWER,
			Location:      models.Location_LOCATION_ALL,
		},
	}, true)

	if cost != 47.0 {
		t.Errorf("unexpected cost %f", cost)
	}
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}
