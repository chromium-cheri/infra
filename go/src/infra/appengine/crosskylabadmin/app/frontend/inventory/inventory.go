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

	if !req.GetOptions().GetDryrun() {
		return nil, status.Errorf(codes.Unimplemented, "options.dryrun not set")
	}

	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}

	lData, err := pm.fetchLabInventoryData(ctx)
	if err != nil {
		return nil, err
	}
	lab, err := parseInventoryData(lData)
	if err != nil {
		return nil, err
	}
	duts := filterDuts(lab, req.DutSelector)
	_ = duts
	// pick DUTs to swap
	// validate sanity requirements in the request about pool sizes
	// construct response with the plan
	return &fleet.EnsurePoolHealthyResponse{}, nil
}

func (pm *InventoryServerImpl) fetchLabInventoryData(ctx context.Context) (string, error) {
	gc, err := pm.GitilesFactory(ctx, inventoryGitilesHost)
	if err != nil {
		logging.Errorf(ctx, "failed to create gitiles client for %s", inventoryGitilesHost)
		return "", errors.Annotate(err, "create gitiles client").Err()
	}

	req := &gitiles.ArchiveRequest{
		Project: inventoryProject,
		Ref:     inventoryBranch,
		Format:  gitiles.ArchiveRequest_GZIP,
	}
	a, err := gc.Archive(ctx, req)
	if err != nil {
		logging.Errorf(ctx, "failed to obtain gitiles archive for %+v", req)
		return "", errors.Annotate(err, "obtain gitiles archive").Err()
	}
	abuf := bytes.NewBuffer(a.Contents) // takes ownership of a

	tr := tar.NewReader(abuf)
	for {
		h, err := tr.Next()
		switch {
		case err == io.EOF:
			logging.Errorf(ctx, "lab inventory data file (%s) not found in gitiles archive", labInventoryPath)
			return "", errors.New("lab inventory data not found in gitiles archive")
		case err != nil:
			return "", errors.Annotate(err, "read gitiles archive").Err()
		default:
			// good case
		}
		if h.Name != labInventoryPath {
			continue
		}

		var lData []byte
		_, err = tr.Read(lData)
		if err == io.EOF {
			return string(lData), nil
		} else {
			return "", errors.Annotate(err, "extract inventory archive").Err()
		}
	}
	return "", errors.New("unreachable code")
}

func parseInventoryData(data string) (*inventory.Lab, error) {
	lab := inventory.Lab{}
	if err := proto.UnmarshalText(data, &lab); err != nil {
		return nil, errors.Annotate(err, "load lab inventory").Err()
	}
	return &lab, nil
}

func filterDuts(lab *inventory.Lab, sel *fleet.DutSelector) []*inventory.DeviceUnderTest {
	m := sel.GetModel()
	duts := []*inventory.DeviceUnderTest{}
	for _, d := range lab.Duts {
		if d.GetCommon().GetLabels().GetModel() == m {
			duts = append(duts, d)
		}
	}
	return duts
}
