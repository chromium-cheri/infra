// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package frontend

import (
	"go.chromium.org/luci/common/proto/gitiles"
	"go.chromium.org/luci/grpc/grpcutil"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/app/clients"
)

// TODO(pprabhu) All these come from luci-config
const (
	inventoryGitilesHost = "chrome-internal.googlesource.com"
	inventoryProject     = "chromeos/infra_internal/skylab_inventory"
	labInventoryPath     = "data/skylab/lab.textpb"
)

// GitilesFactory is a contsructor for a GerritClient
type GitilesFactory func(c context.Context, host string) (gitiles.GitilesClient, error)

// InventoryServerImpl implements the fleet.InventoryServer interface.
type InventoryServerImpl struct {
	// GitilesFactory is an optional factory function for creating gitiles client.
	//
	// If GitilesFactory is nil, clients.NewGitilesClient is used.
	GitilesFactory GitilesFactory
}

func (pms *InventoryServerImpl) newGitilesClient(c context.Context, host string) (gitiles.GitilesClient, error) {
	if pms.GitilesFactory != nil {
		return pms.GitilesFactory(c, host)
	}
	return clients.NewGitilesClient(c, host)
}

// EnsurePoolHealthy implements the method from fleet.InventoryServer interface.
func (pm *InventoryServerImpl) EnsurePoolHealthy(ctx context.Context, req *fleet.EnsurePoolHealthyRequest) (resp *fleet.EnsurePoolHealthyResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}

	if !req.GetOptions().GetDryrun() {
		return nil, status.Errorf(codes.Unimplemented, "Not implemented without options.dryrun")
	}

	// Get latest inventory file from gitiles
	// Parse it into proto
	// get DUTs filtered by selectors
	// validate sanity requirements in the request about pool sizes
	// pick DUTs to swap
	// construct response with the plan
	return nil, status.Errorf(codes.Unimplemented, "inventory has no implementation yet")
}
