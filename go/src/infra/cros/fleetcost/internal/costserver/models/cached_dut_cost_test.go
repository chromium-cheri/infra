// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package models_test

import (
	"context"
	"testing"
	"time"

	"go.chromium.org/luci/gae/service/datastore"

	fleetcostpb "infra/cros/fleetcost/api/models"
	"infra/cros/fleetcost/internal/costserver/models"
	"infra/cros/fleetcost/internal/costserver/testsupport"
)

// TestCachedDUTCostEntitySimple tests putting a cached DUT into datastore and extracting it back out.
func TestCachedDUTCostEntitySimple(t *testing.T) {
	t.Parallel()

	tf := testsupport.NewFixture(context.Background(), t)

	if err := datastore.Put(tf.Ctx, &models.CachedDUTCostEntity{
		Hostname: "hostname",
		CostResult: &fleetcostpb.CostResult{
			SharedCost: 34.00,
		},
		ExpirationTime: time.Unix(1, 4).UTC(),
	}); err != nil {
		t.Errorf("unexpected error: %s", err)
	}

	var destination []*models.CachedDUTCostEntity
	if err := datastore.GetAll(tf.Ctx, datastore.NewQuery(models.CachedDUTCostKind), &destination); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}
