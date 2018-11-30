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

package inventory

import (
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/gitiles"
	"go.chromium.org/luci/grpc/grpcutil"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/app/clients"
	"infra/libs/skylab/inventory"
)

// TODO(pprabhu) All these come from luci-config
const (
	inventoryGitilesHost = "chrome-internal.googlesource.com"
	inventoryProject     = "chromeos/infra_internal/skylab_inventory"
	inventoryBranch      = "master"
	inventoryEnvironment = "ENVIRONMENT_STAGING"
	labInventoryPath     = "data/skylab/lab.textpb"
)

// GitilesFactory is a contsructor for a GerritClient
type GitilesFactory func(c context.Context, host string) (gitiles.GitilesClient, error)

type TrackerFactory func() fleet.TrackerServer

// InventoryServerImpl implements the fleet.InventoryServer interface.
type InventoryServerImpl struct {
	// GitilesFactory is an optional factory function for creating gitiles client.
	//
	// If GitilesFactory is nil, clients.NewGitilesClient is used.
	GitilesFactory GitilesFactory

	// TrackerServerFactory is a required factory function for creating a tracker object.
	//
	// TODO(pprabhu) Move tracker/tasker to individual sub-packages and make this
	// factory function optional.
	TrackerFactory TrackerFactory
}

func (is *InventoryServerImpl) newGitilesClient(c context.Context, host string) (gitiles.GitilesClient, error) {
	if is.GitilesFactory != nil {
		return is.GitilesFactory(c, host)
	}
	return clients.NewGitilesClient(c, host)
}

// EnsurePoolHealthy implements the method from fleet.InventoryServer interface.
func (is *InventoryServerImpl) EnsurePoolHealthy(ctx context.Context, req *fleet.EnsurePoolHealthyRequest) (resp *fleet.EnsurePoolHealthyResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	if !req.GetOptions().GetDryrun() {
		return nil, status.Errorf(codes.Unimplemented, "options.dryrun not set")
	}

	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}

	gc, err := is.newGitilesClient(ctx, inventoryGitilesHost)
	if err != nil {
		return nil, errors.Annotate(err, "create gitiles client").Err()
	}

	lab, err := fetchLabInventory(ctx, gc)
	if err != nil {
		return nil, err
	}

	duts := selectDutsFromInventory(lab, req.DutSelector)
	if len(duts) == 0 {
		// Technically correct: No DUTs were selected so both target and spare are
		// empty and healthy and no changes were required.
		return &fleet.EnsurePoolHealthyResponse{}, nil
	}

	pb, err := newPoolBalancer(duts, req.TargetPool, req.SparePool)
	if err := setDutHealths(ctx, is.TrackerFactory(), pb); err != nil {
		return nil, err
	}
	logging.Debugf(ctx, "Pool balancer initial state: %+v", pb)

	// TODO(pprabhu) What happens when we don't get health response for some target / spare DUTs?
	// TODO(pprabhu) validate sanity requirements in the request about pool sizes

	// TODO(pprabhu) Actually do some swapping boy!

	changes, failures := pb.EnsureTargetHealthy()
	return &fleet.EnsurePoolHealthyResponse{
		Failures: failures,
		TargetPoolStatus: &fleet.PoolStatus{
			Size:         int32(len(pb.Target)),
			HealthyCount: int32(pb.TargetHealthyCount()),
		},
		SparePoolStatus: &fleet.PoolStatus{
			Size:         int32(len(pb.Spare)),
			HealthyCount: int32(pb.SpareHealthyCount()),
		},
		Changes: changes,
	}, nil
}

func selectDutsFromInventory(lab *inventory.Lab, sel *fleet.DutSelector) []*inventory.DeviceUnderTest {
	//TODO: Filter by environment as well.
	m := sel.GetModel()
	duts := []*inventory.DeviceUnderTest{}
	for _, d := range lab.Duts {
		if d.GetCommon().GetEnvironment().String() == inventoryEnvironment && d.GetCommon().GetLabels().GetModel() == m {
			duts = append(duts, d)
		}
	}
	return duts
}
