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
	"archive/tar"
	"bytes"
	"io"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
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

	lData, err := is.fetchLabInventoryData(ctx)
	if err != nil {
		return nil, err
	}
	lab, err := parseInventoryData(lData)
	if err != nil {
		return nil, err
	}
	duts := selectDutsFromInventory(lab, req.DutSelector)
	if len(duts) == 0 {
		// Technically correct: No DUTs were selected so both target and spare are
		// empty and healthy and no changes were required.
		return &fleet.EnsurePoolHealthyResponse{}, nil
	}

	dutPools := inventoryDutPools(duts)

	targetDutIds, ok := dutPools[req.TargetPool]
	if !ok {
		// TODO(pprabhu) Add a "successful" response after adding a test.
	}
	targetHealths, err := is.getDutHealths(ctx, targetDutIds)
	if err != nil {
		return nil, err
	}

	spareDutIds := dutPools[req.SparePool]
	if !ok {
		spareDutIds = []string{}
	}
	spareHealths, err := is.getDutHealths(ctx, spareDutIds)
	if err != nil {
		return nil, err
	}

	// TODO(pprabhu) What happens when we don't get health response for some target / spare DUTs?
	// TODO(pprabhu) validate sanity requirements in the request about pool sizes

	// TODO(pprabhu) Actually do some swapping boy!

	return &fleet.EnsurePoolHealthyResponse{
		TargetPoolStatus: &fleet.PoolStatus{
			Size:         int32(len(targetDutIds)),
			HealthyCount: countHealthy(targetHealths),
		},
		SparePoolStatus: &fleet.PoolStatus{
			Size:         int32(len(spareDutIds)),
			HealthyCount: countHealthy(spareHealths),
		},
	}, nil
}

func (is *InventoryServerImpl) fetchLabInventoryData(ctx context.Context) (string, error) {
	gc, err := is.GitilesFactory(ctx, inventoryGitilesHost)
	if err != nil {
		return "", errors.Annotate(err, "create gitiles client").Err()
	}

	req := &gitiles.ArchiveRequest{
		Project: inventoryProject,
		Ref:     inventoryBranch,
		Format:  gitiles.ArchiveRequest_GZIP,
	}
	a, err := gc.Archive(ctx, req)
	if err != nil {
		return "", errors.Annotate(err, "obtain gitiles archive").Err()
	}
	// takes ownership of a, so protect against unintentional use of below.
	abuf := bytes.NewBuffer(a.Contents)
	a = nil

	tr := tar.NewReader(abuf)
	for {
		h, err := tr.Next()
		switch {
		case err == io.EOF:
			return "", errors.New("lab inventory data not found in gitiles archive")
		case err != nil:
			return "", errors.Annotate(err, "read gitiles archive").Err()
		default:
			// good case
		}
		if h.Name != labInventoryPath {
			continue
		}

		lData := make([]byte, h.Size)
		n, err := tr.Read(lData)
		if err == io.EOF {
			return string(lData[:n]), nil
		} else {
			return "", errors.Annotate(err, "extract inventory archive").Err()
		}
	}
	return "", errors.New("unreachable code")
}

func (is *InventoryServerImpl) getDutHealths(ctx context.Context, dutIds []string) (map[string]fleet.Health, error) {
	resp := make(map[string]fleet.Health)
	sels := make([]*fleet.BotSelector, 0, len(dutIds))
	for _, d := range dutIds {
		sels = append(sels, &fleet.BotSelector{DutId: d})
	}
	tr := is.TrackerFactory()
	sbr, err := tr.SummarizeBots(ctx, &fleet.SummarizeBotsRequest{Selectors: sels})
	if err != nil {
		return resp, errors.Annotate(err, "get bot summaries").Err()
	}

	for _, s := range sbr.Bots {
		resp[s.DutId] = s.Health
	}
	return resp, nil
}

func parseInventoryData(data string) (*inventory.Lab, error) {
	lab := inventory.Lab{}
	if err := proto.UnmarshalText(data, &lab); err != nil {
		return nil, errors.Annotate(err, "load lab inventory").Err()
	}
	return &lab, nil
}

func selectDutsFromInventory(lab *inventory.Lab, sel *fleet.DutSelector) []*inventory.DeviceUnderTest {
	m := sel.GetModel()
	duts := []*inventory.DeviceUnderTest{}
	for _, d := range lab.Duts {
		if d.GetCommon().GetLabels().GetModel() == m {
			duts = append(duts, d)
		}
	}
	return duts
}

func inventoryDutPools(duts []*inventory.DeviceUnderTest) map[string][]string {
	dp := make(map[string][]string)
	for _, d := range duts {
		for _, ep := range d.GetCommon().GetLabels().GetCriticalPools() {
			p := ep.String()
			id := d.GetCommon().GetId()
			if id == "" {
				// TODO(pprabhu) Do something! Inventory has a DUT with no ID!
			}
			_, ok := dp[p]
			if !ok {
				dp[p] = []string{}
			}
			dp[p] = append(dp[p], id)
		}
	}
	return dp
}

func countHealthy(dutHealths map[string]fleet.Health) int32 {
	count := 0
	for _, h := range dutHealths {
		if h == fleet.Health_Healthy {
			count += 1
		}
	}
	return int32(count)
}
