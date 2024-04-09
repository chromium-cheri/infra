// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package models_test

import (
	"context"
	"testing"
	"time"

	"go.chromium.org/luci/gae/service/datastore"

	"infra/cros/fleetcost/internal/costserver/models"
	"infra/cros/fleetcost/internal/costserver/testsupport"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

// TestCachedDUTEntitySimple tests putting a cached DUT into datastore and extracting it back out.
func TestCachedDUTEntitySimple(t *testing.T) {
	t.Parallel()

	tf := testsupport.NewFixture(context.Background(), t)

	if err := datastore.Put(tf.Ctx, &models.CachedDUTEntity{
		Hostname: "hostname",
		GetDeviceDataResponse: &ufsAPI.GetDeviceDataResponse{
			ResourceType: ufsAPI.GetDeviceDataResponse_RESOURCE_TYPE_CHROMEOS_DEVICE,
		},
		ExpirationTime: time.Unix(1, 4).UTC(),
	}); err != nil {
		t.Errorf("unexpected error: %s", err)
	}

	var destination []*models.CachedDUTEntity
	if err := datastore.GetAll(tf.Ctx, datastore.NewQuery(models.CachedDUTKind), &destination); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}
