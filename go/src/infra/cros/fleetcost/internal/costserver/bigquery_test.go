// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package costserver_test

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"

	fleetcostAPI "infra/cros/fleetcost/api/rpc"
	testsupport "infra/cros/fleetcost/internal/costserver/testsupport"
	models "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

func TestRepopulateCache(t *testing.T) {
	t.Parallel()

	tf := testsupport.NewFixture(context.Background(), t)

	tf.RegisterListMachineLSEs(gomock.Any(), &ufsAPI.ListMachineLSEsResponse{
		MachineLSEs: []*models.MachineLSE{
			{
				Hostname: "fake-octopus-dut-1",
			},
		},
	})

	_, err := tf.Frontend.RepopulateCache(tf.Ctx, &fleetcostAPI.RepopulateCacheRequest{})

	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}
