// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package costserver

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/sync/dispatcher"
	"go.chromium.org/luci/common/sync/dispatcher/buffer"

	fleetcostAPI "infra/cros/fleetcost/api/rpc"
	"infra/cros/fleetcost/internal/site"
	ufspb "infra/unifiedfleet/api/v1/rpc"
)

// PersistToBigquery persists the current cost indicators to BigQuery.
//
// Or rather, it would, if it were implemented, which it is not.
func (f *FleetCostFrontend) PersistToBigquery(ctx context.Context, request *fleetcostAPI.PersistToBigqueryRequest) (*fleetcostAPI.PersistToBigqueryResponse, error) {
	return nil, errors.New("not yet implemented")
}

// RepopulateCache repopulates the datastore cache ahead of persisting to bigquery.
func (f *FleetCostFrontend) RepopulateCache(ctx context.Context, request *fleetcostAPI.RepopulateCacheRequest) (*fleetcostAPI.RepopulateCacheResponse, error) {
	const stride = 1000

	cacheUpdater, err := dispatcher.NewChannel(
		ctx,
		&dispatcher.Options[string]{
			Buffer: buffer.Options{
				MaxLeases: 100,
			},
		},
		func(data *buffer.Batch[string]) error {
			for _, item := range data.Data {
				if _, err := f.GetCostResult(ctx, &fleetcostAPI.GetCostResultRequest{
					Hostname: item.Item,
					// TODO(gregorynisbet): Do we want to force an update here?
					ForceUpdate: false,
				}); err != nil {
					return err
				}
			}
			return nil
		},
	)
	if err != nil {
		return nil, errors.Annotate(err, "constructing channel").Err()
	}
	defer cacheUpdater.CloseAndDrain(ctx)

	token := ""
	for i := 1; i <= site.MaxIterations; i++ {
		resp, err := f.fleetClient.ListMachineLSEs(ctx, &ufspb.ListMachineLSEsRequest{
			PageSize:  stride,
			PageToken: token,
		})
		token = resp.GetNextPageToken()
		if token == "" {
			return &fleetcostAPI.RepopulateCacheResponse{}, nil
		}
		if err != nil {
			return nil, errors.Annotate(err, "listing machines").Err()
		}
		for _, machine := range resp.GetMachineLSEs() {
			cacheUpdater.C <- machine.GetHostname()
		}
	}
	panic(fmt.Sprintf("loop count exceeded max iterations %d", site.MaxIterations))
}
