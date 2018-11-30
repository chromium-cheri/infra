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
	"fmt"
	"net/http"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/gerrit"
	"go.chromium.org/luci/common/proto/gitiles"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/server/auth"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/app/clients"
	"infra/libs/skylab/inventory"

	gogerrit "github.com/andygrunwald/go-gerrit"
)

// TODO(pprabhu) All these come from luci-config
const (
	inventoryGerritHost  = "chrome-internal-review.googlesource.com"
	inventoryGitilesHost = "chrome-internal.googlesource.com"
	inventoryProject     = "chromeos/infra_internal/skylab_inventory"
	inventoryBranch      = "master"
	inventoryEnvironment = "ENVIRONMENT_STAGING"
	labInventoryPath     = "data/skylab/lab.textpb"
)

// GerritFactory is a contsructor for a GerritClient
type GerritFactory func(c context.Context, host string) (gerrit.GerritClient, error)

// GitilesFactory is a contsructor for a GerritClient
type GitilesFactory func(c context.Context, host string) (gitiles.GitilesClient, error)

type TrackerFactory func() fleet.TrackerServer

// InventoryServerImpl implements the fleet.InventoryServer interface.
type InventoryServerImpl struct {
	// GerritFactory is an optional factory function for creating gerrit client.
	//
	// If GerritFactory is nil, clients.NewGerritClient is used.
	GerritFactory GerritFactory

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

func (is *InventoryServerImpl) newGerritClient(c context.Context, host string) (gerrit.GerritClient, error) {
	if is.GerritFactory != nil {
		return is.GerritFactory(c, host)
	}
	return clients.NewGerritClient(c, host)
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
	ret := &fleet.EnsurePoolHealthyResponse{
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
	}
	if req.GetOptions().GetDryrun() {
		return ret, nil
	}

	if err := applyChanges(lab, changes); err != nil {
		return ret, errors.Annotate(err, "apply balance pool changes").Err()
	}

	gerritC, err := is.newGerritClient(ctx, inventoryGerritHost)
	if err != nil {
		return nil, errors.Annotate(err, "create gerrit client").Err()
	}
	u, err := commitInventory(ctx, gerritC, lab)
	/*
		gerritC, err := getGerritClient(ctx)
		u, err := commitInventory2(ctx, gerritC, lab)
	*/
	ret.Url = u
	return ret, err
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

func applyChanges(lab *inventory.Lab, changes []*fleet.PoolChange) error {
	oldPool := make(map[string]inventory.SchedulableLabels_DUTPool)
	newPool := make(map[string]inventory.SchedulableLabels_DUTPool)
	for _, c := range changes {
		oldPool[c.DutId] = inventory.SchedulableLabels_DUTPool(inventory.SchedulableLabels_ECType_value[c.OldPool])
		newPool[c.DutId] = inventory.SchedulableLabels_DUTPool(inventory.SchedulableLabels_ECType_value[c.NewPool])
	}

	for _, d := range lab.Duts {
		id := d.GetCommon().GetId()
		if np, ok := newPool[id]; ok {
			ls := d.GetCommon().GetLabels().GetCriticalPools()
			if ls == nil {
				return fmt.Errorf("critical pools missing for dut %s", id)
			}
			removeOld(ls, oldPool[id])
			ls = append(ls, np)
			d.GetCommon().GetLabels().CriticalPools = ls
		}
	}
	return nil
}

func removeOld(ls []inventory.SchedulableLabels_DUTPool, old inventory.SchedulableLabels_DUTPool) {
	for i, l := range ls {
		if l == old {
			copy(ls[i:], ls[i+1:])
			ls[len(ls)] = inventory.SchedulableLabels_DUT_POOL_INVALID
			ls = ls[:len(ls)-1]
			return
		}
	}
}

func getGerritClient(c context.Context) (*gogerrit.Client, error) {
	tr, err := auth.GetRPCTransport(c, auth.AsSelf,
		auth.WithScopes("https://www.googleapis.com/auth/gerritcodereview"))
	if err != nil {
		return nil, err
	}

	client, err := gogerrit.NewClient(fmt.Sprintf("http://%s", inventoryGerritHost), &http.Client{Transport: tr})
	if err != nil {
		return nil, err
	}
	// This is a workaround to force the client lib to prepend /a to paths.
	client.Authentication.SetCookieAuth("not-used", "not-used")
	return client, nil
}

func commitInventory2(ctx context.Context, client *gogerrit.Client, lab *inventory.Lab) (string, error) {
	changeID := ""
	defer func() {
		if changeID != "" {
			abandonChange(ctx, changeID)
		}
	}()

	ci, _, err := client.Changes.CreateChange(&gogerrit.ChangeInfo{
		Project: inventoryProject,
		Branch:  inventoryBranch,
		Subject: "balance pool from XXX[insert self reference here]",
	})
	if err != nil {
		return "", errors.Annotate(err, "commit inventory changes").Err()
	}
	changeID = ci.ChangeID

	if _, err = client.Changes.ChangeFileContentInChangeEdit(changeID, labInventoryPath, "blah"); err != nil {
		return changeURL(changeID), errors.Annotate(err, "commit inventory changes").Err()
	}
	if _, err = client.Changes.PublishChangeEdit(changeID, ""); err != nil {
		return changeURL(changeID), errors.Annotate(err, "commit inventory changes").Err()
	}

	// TODO submit.
	cu := changeURL(changeID)
	changeID = "" // Do not abandon change
	return cu, nil
}
