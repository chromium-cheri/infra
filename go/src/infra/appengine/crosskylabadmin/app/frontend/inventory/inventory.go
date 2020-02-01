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

// Package inventory implements the fleet.Inventory service end-points of
// corsskylabadmin.
package inventory

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/kylelemons/godebug/pretty"
	"go.chromium.org/chromiumos/infra/proto/go/device"
	"go.chromium.org/chromiumos/infra/proto/go/lab_platform"
	"go.chromium.org/chromiumos/infra/proto/go/manufacturing"
	authclient "go.chromium.org/luci/auth"
	gitilesApi "go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/gerrit"
	"go.chromium.org/luci/common/proto/gitiles"
	"go.chromium.org/luci/common/retry"
	"go.chromium.org/luci/common/retry/transient"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	"golang.org/x/net/context"
	"golang.org/x/oauth2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/app/clients"
	"infra/appengine/crosskylabadmin/app/config"
	"infra/appengine/crosskylabadmin/app/frontend/internal/datastore/dronecfg"
	dataSV "infra/appengine/crosskylabadmin/app/frontend/internal/datastore/stableversion"
	"infra/appengine/crosskylabadmin/app/frontend/internal/gitstore"
	"infra/appengine/drone-queen/api"
	sv "infra/libs/cros/stableversion"
	"infra/libs/cros/stableversion/git"
	"infra/libs/skylab/inventory"
)

// GerritFactory is a contsructor for a GerritClient
type GerritFactory func(c context.Context, host string) (gerrit.GerritClient, error)

// GitilesFactory is a contsructor for a GerritClient
type GitilesFactory func(c context.Context, host string) (gitiles.GitilesClient, error)

// SwarmingFactory is a constructor for a SwarmingClient.
type SwarmingFactory func(c context.Context, host string) (clients.SwarmingClient, error)

// TrackerFactory is a constructor for a TrackerServer object.
type TrackerFactory func() fleet.TrackerServer

// StableVersionGitClientFactory is a constructor for a git client pointed at the source of truth
// for the stable version information
type StableVersionGitClientFactory func(c context.Context) (git.ClientInterface, error)

// ServerImpl implements the fleet.InventoryServer interface.
type ServerImpl struct {
	// GerritFactory is an optional factory function for creating gerrit client.
	//
	// If GerritFactory is nil, clients.NewGerritClient is used.
	GerritFactory GerritFactory

	// GitilesFactory is an optional factory function for creating gitiles client.
	//
	// If GitilesFactory is nil, clients.NewGitilesClient is used.
	GitilesFactory GitilesFactory

	// SwarmingFactory is an optional factory function for creating clients.
	//
	// If SwarmingFactory is nil, clients.NewSwarmingClient is used.
	SwarmingFactory SwarmingFactory

	// TrackerServerFactory is a required factory function for creating a tracker object.
	//
	// TODO(pprabhu) Move tracker/tasker to individual sub-packages and inject
	// dependencies directly (instead of factory functions).
	TrackerFactory TrackerFactory

	// StableVersionGitClientFactory
	StableVersionGitClientFactory StableVersionGitClientFactory

	// updateLimiter rate limits UpdateDutLabels.
	updateLimiter     rateLimiter
	updateLimiterOnce sync.Once
}

type getStableVersionRecordsResult struct {
	cros     map[string]string
	faft     map[string]string
	firmware map[string]string
}

var transientErrorRetriesTemplate = retry.ExponentialBackoff{
	Limited: retry.Limited{
		Delay: 200 * time.Millisecond,
		// Don't retry too often, leaving some headroom for clients to retry if they wish.
		Retries: 3,
	},
	// Slow down quickly so as to not flood outbound requests on retries.
	Multiplier: 4,
	MaxDelay:   5 * time.Second,
}

// transientErrorRetries returns a retry.Factory to use on transient errors on
// outbound requests.
func transientErrorRetries() retry.Factory {
	next := func() retry.Iterator {
		it := transientErrorRetriesTemplate
		return &it
	}
	return transient.Only(next)
}

func (is *ServerImpl) newGerritClient(c context.Context, host string) (gerrit.GerritClient, error) {
	if is.GerritFactory != nil {
		return is.GerritFactory(c, host)
	}
	return clients.NewGerritClient(c, host)
}

func (is *ServerImpl) newGitilesClient(c context.Context, host string) (gitiles.GitilesClient, error) {
	if is.GitilesFactory != nil {
		return is.GitilesFactory(c, host)
	}
	return clients.NewGitilesClient(c, host)
}

func (is *ServerImpl) newSwarmingClient(ctx context.Context, host string) (clients.SwarmingClient, error) {
	if is.SwarmingFactory != nil {
		return is.SwarmingFactory(ctx, host)
	}
	return clients.NewSwarmingClient(ctx, host)
}

func (is *ServerImpl) newStore(ctx context.Context) (*gitstore.InventoryStore, error) {
	inventoryConfig := config.Get(ctx).Inventory
	gerritC, err := is.newGerritClient(ctx, inventoryConfig.GerritHost)
	if err != nil {
		return nil, errors.Annotate(err, "create inventory store").Err()
	}
	gitilesC, err := is.newGitilesClient(ctx, inventoryConfig.GitilesHost)
	if err != nil {
		return nil, errors.Annotate(err, "create inventory store").Err()
	}
	return gitstore.NewInventoryStore(gerritC, gitilesC), nil
}

func (is *ServerImpl) newInventoryClient(ctx context.Context) (inventoryClient, error) {
	cfg := config.Get(ctx).InventoryProvider
	gitstore, err := is.newStore(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "create duo client").Err()
	}

	client, err := newDuoClient(ctx, gitstore, cfg.GetHost(), int(cfg.GetTrafficRatio()))
	if err != nil {
		return nil, errors.Annotate(err, "create duo client").Err()
	}
	return client, nil
}

func (is *ServerImpl) newStableVersionGitClient(ctx context.Context) (git.ClientInterface, error) {
	if is.StableVersionGitClientFactory != nil {
		return is.StableVersionGitClientFactory(ctx)
	}
	hc, err := getAuthenticatedHTTPClient(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "newStableVersionGitClient").Err()
	}
	return getStableVersionGitClient(ctx, hc)
}

// UpdateManufacturingConfig backfill parts of manufacturing config to inventory V1.
func (is *ServerImpl) UpdateManufacturingConfig(ctx context.Context, req *fleet.UpdateManufacturingConfigRequest) (resp *fleet.UpdateManufacturingConfigResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	cfg := config.Get(ctx).Inventory
	gitilesC, err := is.newGitilesClient(ctx, cfg.GitilesHost)
	if err != nil {
		return nil, errors.Annotate(err, "fail to update manufacturing config").Err()
	}
	configs, err := GetManufacturingConfig(ctx, gitilesC)
	if err != nil {
		return nil, errors.Annotate(err, "fail to fetch manufacturing configs").Err()
	}
	store, err := is.newStore(ctx)
	if err != nil {
		return nil, err
	}
	if err := store.Refresh(ctx); err != nil {
		return nil, errors.Annotate(err, "fail to refresh inventory store").Err()
	}
	url, err := updateManufacturingConfig(ctx, configs, store)
	if err != nil {
		return nil, err
	}
	logging.Infof(ctx, "successfully update manufacturing config: %s", url)

	return &fleet.UpdateManufacturingConfigResponse{
		ChangeUrl: url,
	}, nil
}

// BackfillHWID backfill missing HWIDs to inventory V1.
func (is *ServerImpl) BackfillHWID(ctx context.Context, req *fleet.BackfillHWIDRequest) (resp *fleet.BackfillHWIDResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	store, err := is.newStore(ctx)
	if err != nil {
		return nil, err
	}
	if err := store.Refresh(ctx); err != nil {
		return nil, errors.Annotate(err, "fail to refresh inventory store").Err()
	}
	url, err := backfillHWID(ctx, store)
	if err != nil {
		return nil, err
	}
	logging.Infof(ctx, "successfully backfill HWIDs: %s", url)

	return &fleet.BackfillHWIDResponse{
		ChangeUrl: url,
	}, nil
}

var hostToHWID = map[string]string{
	"chromeos6-row16-rack10-host14":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row16-rack10-host15":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row16-rack10-host16":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row16-rack10-host10":   "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack10-host11":   "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack10-host12":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row16-rack10-host13":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos15-row14a-rack8-host10":  "KIP D6A-G4D-27Y-A4T DEV",
	"chromeos6-row16-rack10-host18":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row16-rack10-host19":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row14-rack22-host7":    "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack22-host6":    "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack22-host4":    "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack22-host3":    "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row10-rack12-host19":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack12-host14":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack12-host15":   "HELIOS TEST 0878",
	"chromeos6-row10-rack12-host16":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack12-host10":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack12-host11":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack12-host12":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row14-rack22-host8":    "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos15-row14a-rack3-host1":   "REKS B25-E2F-U3Q-A9Q",
	"chromeos6-row16-rack11-host20":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos15-row14a-rack3-host2":   "KIP C5A-G2K-P3I-A3G",
	"chromeos15-row4-rack4-host5":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos6-row10-rack20-host10":   "FLEEX D6B-B3D-G5P-P3J-B5A-A7E",
	"chromeos15-row4-rack4-host7":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos15-row4-rack4-host6":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row14-rack22-host17":   "BLUEBIRD C4B-A2D-C3K-H6A-A8O",
	"chromeos6-row12-rack16-host9":    "MIMROCK C4B-A2A-A4K-R6K-W5A",
	"chromeos15-row14a-rack3-host5":   "KEVIN D25-A2Q-B2B-M8Q",
	"chromeos6-row1-rack16-host9":     "RELM D25-B3F-I4G-I5B",
	"chromeos6-row14-rack11-host14":   "PHASER360 D4C-B3B-B4Q-C65-N2A-48P",
	"chromeos6-row14-rack11-host17":   "PHASER360 D4B-B2B-B4Q-R7P-52A-Y2C-A8N",
	"chromeos6-row13-rack10-host9":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos15-row4-rack6-host2":     "CANDY C6A-D4I-26A-A9F",
	"chromeos15-row5-rack3-host2":     "PAINE D25-C2F-B3A-A3Y",
	"chromeos6-row13-rack10-host5":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row10-rack10-host5":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row14-rack11-host19":   "PHASER360 D4B-B2B-B4Q-R7P-52A-Y2B-A6M",
	"chromeos6-row10-rack10-host1":    "CELES E25-B6C-I7D-B6A-A9F",
	"chromeos6-row13-rack10-host3":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row10-rack10-host3":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack18-host15":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack18-host17":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row16-rack8-host13":    "KODAMA-FCVS B2I-H3K-I2A-M4F-F6A-A2N",
	"chromeos6-row13-rack18-host11":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack18-host13":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos15-row5-rack3-host6":     "SAMUS E25-H7M-G6R",
	"chromeos6-row10-rack11-host19":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack11-host18":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row13-rack16-host21":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos15-row5-rack3-host5":     "KEFKA D25-A4F-O2W-A2E-I9X",
	"chromeos6-row10-rack11-host11":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack11-host10":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack11-host13":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos15-row5-rack3-host4":     "BOB E25-A6A-A7I-E9Q-A4R",
	"chromeos6-row10-rack11-host15":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack11-host14":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack11-host17":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos15-row4-rack7-host7":     "ATLAS G8B-A5K-B4L-72H-446",
	"chromeos6-row12-rack5-host22":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack5-host20":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row13-rack6-host21":    "AKALI C5B-A4B-E3K-62Q-A8E",
	"chromeos15-row4-rack7-host5":     "KEVIN D25-A3E-B2A-O8Y",
	"chromeos6-row16-rack12-host6":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos2-row8-rack4-host22":     "KEFKA D25-B3H-L8W-A4E-Q2Q",
	"chromeos4-row5-rack6-host7":      "GANDOF D25-A4G-B5Q-A7U",
	"chromeos1-row1-rack11-host6":     "NOCTURNE TEST 3421",
	"chromeos1-row1-rack11-host1":     "VORTICON B2B-A4D-B2K-M9C-I2K",
	"chromeos6-row14-rack24-host19":   "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row16-rack8-host17":    "KODAMA-FCVS B2I-H3K-I2A-M4F-F6A-A2N",
	"chromeos4-row12-rack9-host15":    "CHELL C25-H5G-L4A-A9R",
	"chromeos6-row14-rack22-host9":    "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos7-row1-rack1-host9":      "KOHAKU A3B-B2A-B3F-45S",
	"chromeos2-row2-rack8-host11":     "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos7-row1-rack1-host3":      "KOHAKU A3B-B3A-B3F-48X",
	"chromeos7-row1-rack1-host1":      "KOHAKU TEST 1953",
	"chromeos7-row1-rack1-host7":      "KOHAKU A3B-B3A-B3F-48X",
	"chromeos7-row1-rack1-host6":      "KOHAKU A3B-B3A-B3F-48X",
	"chromeos15-row2-rack10-host7":    "DROID C2B-A3B-F2S-R2M-I2B",
	"chromeos7-row1-rack1-host4":      "KOHAKU A3B-B3A-B3F-48X",
	"chromeos6-row13-rack19-host1":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack19-host3":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row14-rack12-host15":   "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos6-row13-rack19-host5":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack19-host7":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack19-host9":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row10-rack13-host1":    "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row14-rack19-host16":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row8-rack22-host9":     "JAX C3B-A4D-B4A-45W",
	"chromeos6-row8-rack22-host7":     "JAX C3B-A4D-B4A-45W",
	"chromeos6-row8-rack22-host2":     "JAX C3B-A4D-B4A-45W",
	"chromeos6-row16-rack11-host3":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack11-host7":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack11-host6":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack11-host5":    "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row16-rack11-host4":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos2-row8-rack2-host19":     "SETZER D25-A2E-Y6A-Y3M",
	"chromeos6-row16-rack11-host9":    "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row10-rack13-host4":    "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack2-host18":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row14-rack19-host20":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row10-rack2-host10":    "TREEYA360 B4D-E2A-C3C-22C-I7Q-A4X",
	"chromeos6-row10-rack2-host11":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack2-host12":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack2-host13":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack2-host14":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack2-host15":    "TREEYA360 B4D-E2A-C3C-22C-I7Q-A4X",
	"chromeos6-row10-rack2-host16":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack2-host17":    "TREEYA360 B4D-E2A-C3C-22C-I7Q-A4X",
	"chromeos6-row13-rack5-host21":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row16-rack8-host6":     "KODAMA-FCVS B2I-F3K-I2B-K4F-F6A-A5E",
	"chromeos6-row10-rack12-host7":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos15-row4-rack8-host1":     "LICK A2B-A2A-C3A-R3A-I9R",
	"chromeos6-row16-rack8-host4":     "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos4-row6-rack9-host6":      "CYAN D25-D5N-M6A-A5C",
	"chromeos2-row4-rack7-host1":      "JERRY E25-W3R-S2M-B4Q-A2F",
	"chromeos6-row16-rack5-host8":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack5-host7":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack5-host6":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack5-host5":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack5-host4":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack5-host3":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos4-row11-rack11-host13":   "CYAN D25-C6N-M3A-A7J",
	"chromeos6-row16-rack5-host1":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row8-rack16-host3":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row13-rack17-host19":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack17-host15":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack17-host17":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack9-host21":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack17-host11":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack17-host13":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos15-row14a-rack5-host4":   "KASUMI360 C3B-A3A-B4P-T2K-A6L",
	"chromeos6-row10-rack12-host20":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row16-rack10-host20":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row10-rack14-host20":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row16-rack5-host16":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos15-row5-rack3-host3":     "HANA D3A-D7G-A2A-A2Q-A56",
	"chromeos6-row16-rack8-host11":    "KODAMA-FCVS B2I-F3K-I2B-K4F-F6A-A5E",
	"chromeos4-row5-rack8-host1":      "GANDOF D25-A4F-A3Q-A4Y",
	"chromeos2-row6-rack5-host21":     "KEFKA D25-A4F-O2W-A2E-I9X",
	"chromeos15-row5-rack3-host7":     "TREEYA360-XFUX A3B-A2C-B3B-I5C-Y9O",
	"chromeos6-row16-rack8-host15":    "KODAMA-FCVS B2I-H3K-I2A-M4F-F6A-A2N",
	"chromeos6-row16-rack8-host16":    "KODAMA-FCVS B2I-H3K-I2A-M4F-F6A-A2N",
	"chromeos6-row13-rack3-host13":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row16-rack8-host19":    "KODAMA-FCVS B2I-H3K-I2A-M4F-F6A-A2N",
	"chromeos6-row14-rack18-host8":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack18-host9":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row13-rack3-host11":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos4-row11-rack10-host19":   "CYAN D25-D5B-E6A-A6M",
	"chromeos6-row14-rack24-host11":   "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row14-rack24-host10":   "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row14-rack24-host13":   "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row14-rack24-host12":   "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row10-rack13-host7":    "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack13-host6":    "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row14-rack24-host17":   "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row14-rack18-host7":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack11-host15":   "PHASER360 D4B-B2B-B4Q-R7P-52A-Y2C-A8N",
	"chromeos4-row12-rack9-host9":     "CHELL C25-H5S-L4A-A7T",
	"chromeos6-row7-rack15-host21":    "AKALI360 C4B-A3A-C3K-P25-A6F",
	"chromeos2-row8-rack2-host3":      "SETZER D25-B2G-A3B-Y6J",
	"chromeos2-row8-rack2-host1":      "SETZER D25-A2E-66A-Y5Z",
	"chromeos6-row13-rack3-host17":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row10-rack13-host19":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row13-rack3-host15":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row10-rack13-host17":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack13-host16":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row13-rack3-host19":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row10-rack13-host13":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row14-rack18-host20":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row16-rack6-host12":    "DRAGONAIR-TMTX A2B-B3B-B3B-F4W-A7V",
	"chromeos6-row16-rack6-host13":    "DRAGONAIR-TMTX A2B-B3B-B3B-F4W-A7V",
	"chromeos6-row16-rack6-host10":    "DRAGONAIR-TMTX A2B-B3B-B3B-F4W-A7V",
	"chromeos6-row16-rack6-host16":    "DRAGONAIR-TMTX A2B-B3B-B3B-F4W-A7V",
	"chromeos6-row13-rack7-host9":     "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row16-rack6-host14":    "DRAGONAIR-TMTX A2B-B3B-B3B-F4U-Q4T",
	"chromeos6-row16-rack6-host18":    "DRAGONAIR-TMTX A2B-B3B-B3B-F4W-A7V",
	"chromeos6-row16-rack6-host19":    "DRAGONAIR-TMTX A2B-B3B-B3B-F4U-Q4T",
	"chromeos6-row13-rack7-host1":     "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row11-rack6-host9":     "SONA C4B-A2D-C5V-O6W-O2U-A77",
	"chromeos6-row19-rack20-host15":   "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos6-row16-rack9-host15":    "KODAMA-FCVS B2I-H3K-I2A-M4F-F6A-A2N",
	"chromeos6-row19-rack20-host17":   "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos6-row16-rack2-host8":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row19-rack20-host11":   "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos6-row16-rack9-host11":    "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos6-row16-rack9-host10":    "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos6-row16-rack2-host4":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row16-rack2-host6":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row16-rack2-host7":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos15-row6-rack9-host4":     "SAMUS E25-H7M-G6R",
	"chromeos6-row19-rack20-host19":   "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos6-row16-rack2-host2":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row16-rack9-host18":    "KODAMA-FCVS B2I-F3K-I2B-K4F-F6A-A5E",
	"chromeos6-row14-rack11-host11":   "PHASER360 D4B-B2B-B4Q-R7P-52A-Y2C-A8N",
	"chromeos6-row13-rack13-host3":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack13-host1":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos4-row2-rack7-host3":      "GUADO D25-E3I-I64",
	"chromeos4-row10-rack6-host21":    "YUNA D25-A3B-L4A-A9C",
	"chromeos6-row13-rack10-host1":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack13-host9":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos15-row14b-rack8-host9":   "SAMUS E25-F7M-G7C",
	"chromeos6-row14-rack11-host18":   "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos4-row10-rack11-host3":    "CHELL C25-B5S-T4A-A6N",
	"chromeos6-row13-rack11-host13":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row16-rack9-host1":     "KODAMA-FCVS B2I-H3K-I2A-M4F-F6A-A2N",
	"chromeos4-row5-rack5-host9":      "GANDOF D25-A4F-A5Q-A9K",
	"chromeos4-row10-rack11-host7":    "CHELL C25-B5S-T4A-A6N",
	"chromeos6-row16-rack9-host6":     "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos4-row10-rack11-host5":    "CHELL C25-H5S-L4A-A7T",
	"chromeos6-row13-rack11-host15":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos4-row13-rack10-host7":    "MONROE D3B-69R",
	"chromeos6-row16-rack9-host9":     "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos6-row13-rack11-host19":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos4-row13-rack10-host8":    "MONROE D3B-69R",
	"chromeos6-row16-rack6-host17":    "DRAGONAIR-TMTX A2B-B3B-B3B-F4U-Q4T",
	"chromeos15-row4-rack6-host3":     "CANDY TEST A-A 1345",
	"chromeos3-row6-rack1-host12":     "EVE D6B-A4E-D4H-F8N-P8A-A2N",
	"chromeos3-row6-rack1-host13":     "ATLAS G8B-A5K-B4L-72H-446",
	"chromeos4-row5-rack5-host21":     "GANDOF D25-A4F-A3Q-A4Y",
	"chromeos3-row6-rack1-host14":     "SAMUS E25-H7M-G6R",
	"chromeos15-row2-rack4-host7":     "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos2-row2-rack8-host9":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos2-row2-rack8-host7":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos6-row14-rack12-host12":   "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos6-row14-rack12-host13":   "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos6-row14-rack12-host14":   "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos2-row2-rack8-host3":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos6-row14-rack22-host15":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row14-rack12-host17":   "PHASER360 D4C-B3B-B4Q-C65-N2A-48P",
	"chromeos6-row13-rack14-host19":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack2-host13":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack7-host7":     "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack2-host15":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack2-host17":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack14-host11":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos3-row1-rack1-host3":      "ELM TEST 3839",
	"chromeos6-row13-rack14-host13":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack14-host15":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos15-row3-rack8-host5":     "HELIOS TEST 0878",
	"chromeos6-row13-rack14-host17":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row10-rack2-host6":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack2-host7":     "TREEYA360 B4D-E2A-C3C-22C-I7Q-A4X",
	"chromeos6-row10-rack2-host4":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack2-host5":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos2-row7-rack10-host5":     "ELM D5A-A4A-G4I-A93",
	"chromeos6-row10-rack2-host3":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row13-rack2-host11":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row10-rack2-host1":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row14-rack21-host16":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack11-host12":   "PHASER360 D4B-B2B-B4Q-R7P-52A-Y2B-A6M",
	"chromeos6-row10-rack2-host8":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack2-host9":     "TREEYA360 B4D-E2A-C3C-22C-I7Q-A4X",
	"chromeos6-row10-rack23-host16":   "GRABBITER D6B-B3C-N5P-L74-A4Y-A9Q",
	"chromeos15-row14b-rack4-host3":   "DORP B2B-A5D-D2K-J82-52R",
	"chromeos15-row14b-rack4-host6":   "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos15-row14b-rack4-host7":   "KINDRED TEST 2636",
	"chromeos15-row14b-rack4-host8":   "SCARLET C6B-A2E-C3V-P2M-I7C",
	"chromeos15-row5-rack5-host1":     "SCARLET C6B-A2E-C3V-P2M-I7C",
	"chromeos6-row8-rack22-host13":    "JAX C3B-A4D-B4A-45W",
	"chromeos6-row8-rack22-host12":    "JAX C3B-A4D-B4A-45W",
	"chromeos6-row13-rack18-host7":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row8-rack22-host10":    "JAX C3B-A4D-B4A-45W",
	"chromeos6-row13-rack18-host1":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos15-row3-rack6-host6":     "ATLAS G8B-A5K-B4L-72H-446",
	"chromeos6-row13-rack18-host3":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row8-rack22-host14":    "JAX C3B-A4D-B4A-45W",
	"chromeos4-row11-rack10-host11":   "CYAN D25-C4F-M6A-A6I",
	"chromeos6-row7-rack24-host1":     "SYNDRA C8R-E2S-E63-C4A-A2Z",
	"chromeos6-row8-rack22-host19":    "JAX C3B-A4D-B4A-45W",
	"chromeos6-row7-rack24-host3":     "SYNDRA C8R-E2S-E63-C4A-A2Z",
	"chromeos6-row13-rack18-host9":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row16-rack2-host9":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row16-rack6-host1":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack6-host3":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row14-rack19-host19":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack19-host15":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack19-host14":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row19-rack20-host13":   "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos15-row6-rack8-host3":     "EVE D6B-A4E-D4H-F8N-P8A-A2N",
	"chromeos6-row10-rack3-host9":     "TREEYA360 B4D-E2A-C3C-22C-I7Q-A4X",
	"chromeos6-row13-rack5-host19":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos15-row6-rack9-host5":     "SAMUS E2Q-G7M-G4K",
	"chromeos6-row10-rack3-host8":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos4-row11-rack11-host9":    "CYAN D25-D5N-M6A-A5C",
	"chromeos6-row13-rack12-host13":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row16-rack2-host16":    "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row16-rack2-host17":    "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row16-rack2-host14":    "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row10-rack22-host18":   "ORBATRIX D6B-B3A-O5P-Z2R-Q4T",
	"chromeos6-row16-rack2-host12":    "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row13-rack5-host17":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row16-rack11-host17":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row8-rack15-host4":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row16-rack11-host15":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row13-rack9-host17":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row8-rack15-host1":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos15-row1-rack3-host2":     "SCARLET C6B-A2C-C3V-G7M-I9I",
	"chromeos6-row16-rack11-host11":   "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack11-host10":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row8-rack15-host9":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row13-rack9-host19":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row16-rack11-host19":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row16-rack11-host12":   "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack9-host19":    "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos6-row16-rack11-host16":   "GARG360 B2B-A3B-D2F-A9Y-A65",
	"chromeos6-row16-rack2-host1":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row16-rack2-host3":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row10-rack11-host12":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row16-rack7-host9":     "DRATINI TEST 4583",
	"chromeos4-row10-rack11-host21":   "CHELL C25-B5S-T4A-A6N",
	"chromeos6-row13-rack11-host11":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos15-row14a-rack3-host3":   "LULU D25-P2K-D6W-Q5S",
	"chromeos15-row4-rack11-host2":    "VORTININJA B2B-A4C-C2K-I9N-65T",
	"chromeos15-row4-rack11-host3":    "SHYVANA A6B-A5I-E4V-R67-A5O",
	"chromeos15-row4-rack11-host6":    "GARG A2B-A2C-C2A-A4U-A7B",
	"chromeos15-row4-rack11-host7":    "TREEYA B4C-B2C-C3C-D3L-E4F",
	"chromeos15-row4-rack11-host4":    "KINDRED TEST 2636",
	"chromeos15-row4-rack11-host5":    "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos6-row10-rack3-host4":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack11-host1":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row13-rack19-host21":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row14-rack11-host20":   "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos15-row4-rack7-host4":     "KEVIN D25-A3E-B2A-O8Y",
	"chromeos6-row10-rack11-host3":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row13-rack6-host15":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row14-rack21-host8":    "BLUEBIRD C4B-A2D-C3K-H6A-A8O",
	"chromeos6-row14-rack21-host9":    "BLUEBIRD C4B-A2D-C3K-H6A-A8O",
	"chromeos6-row12-rack6-host15":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row13-rack16-host19":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos15-row4-rack7-host2":     "KEVIN D25-A2Q-B2B-M8Q",
	"chromeos15-row4-rack7-host3":     "KEVIN D25-A2Q-B2B-M8Q",
	"chromeos6-row13-rack16-host15":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos15-row4-rack7-host1":     "ELM D4A-C2A-W3A-A66",
	"chromeos15-row4-rack7-host6":     "ATLAS G8B-A5K-B4L-72H-446",
	"chromeos1-row1-rack4-host1":      "ARCADA-YHYU 0-20-3B9-1F2 C6B-B5I-54E-M7N-E4D-A5S",
	"chromeos6-row14-rack21-host6":    "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row14-rack21-host7":    "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row12-rack6-host10":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos4-row10-rack6-host1":     "YUNA D25-C3A-43I-A9F",
	"chromeos6-row12-rack6-host11":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos2-row2-rack8-host5":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos6-row13-rack11-host21":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos15-row4-rack5-host6":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos6-row13-rack2-host5":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack8-host19":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos4-row10-rack6-host3":     "YUNA D25-A3A-K4A-A6L",
	"chromeos6-row13-rack2-host1":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack2-host3":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row16-rack8-host9":     "DRATINI TEST 4583",
	"chromeos6-row13-rack8-host13":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row16-rack8-host7":     "DRATINI TEST 4583",
	"chromeos6-row13-rack8-host11":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row16-rack8-host5":     "DRATINI TEST 4583",
	"chromeos6-row13-rack8-host17":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row16-rack8-host3":     "DRATINI TEST 4583",
	"chromeos6-row13-rack8-host15":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos15-row14a-rack10-host4":  "KIP D8A-G6I-O7Y-A32",
	"chromeos15-row4-rack6-host6":     "ELM D4A-C2A-G3A-A2B",
	"chromeos6-row16-rack5-host13":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack5-host12":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack5-host10":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos4-row11-rack9-host3":     "CHELL C25-B3G-K6A-A5V",
	"chromeos6-row16-rack5-host15":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack9-host7":     "KODAMA-FCVS B2I-H3K-I2A-M4F-F6A-A2N",
	"chromeos6-row16-rack5-host19":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack5-host18":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row13-rack11-host17":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row14-rack21-host12":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack21-host13":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack21-host10":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack21-host11":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack24-host8":    "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row14-rack21-host17":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack21-host14":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack21-host15":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row16-rack6-host8":     "DRAGONAIR-TMTX A2B-B3B-B3B-F4U-Q4T",
	"chromeos6-row16-rack9-host12":    "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos6-row14-rack21-host19":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row16-rack7-host11":    "DRATINI TEST 4583",
	"chromeos6-row16-rack7-host10":    "DRATINI TEST 4583",
	"chromeos6-row16-rack7-host13":    "DRATINI TEST 4583",
	"chromeos6-row16-rack7-host12":    "DRATINI TEST 4583",
	"chromeos6-row16-rack7-host15":    "DRATINI TEST 4583",
	"chromeos6-row16-rack7-host14":    "DRATINI TEST 4583",
	"chromeos6-row16-rack7-host17":    "DRATINI TEST 4583",
	"chromeos6-row16-rack7-host16":    "DRATINI TEST 4583",
	"chromeos6-row16-rack7-host19":    "DRATINI TEST 4583",
	"chromeos6-row14-rack12-host20":   "PHASER360 D4C-B3B-B4Q-C65-N2A-48P",
	"chromeos6-row13-rack8-host5":     "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row16-rack9-host8":     "KODAMA-FCVS B2I-C3K-I2C-E2B-B6A-A36",
	"chromeos6-row13-rack8-host3":     "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos15-row14a-rack3-host4":   "CELES D25-B4A-E8A-A2E",
	"chromeos6-row13-rack8-host1":     "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row16-rack3-host13":    "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row16-rack10-host8":    "KODAMA-FCVS B2I-F3K-I2B-K4F-F6A-A5E",
	"chromeos6-row16-rack10-host9":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack10-host6":    "KODAMA-FCVS B2I-F3K-I2B-K4F-F6A-A5E",
	"chromeos6-row16-rack10-host7":    "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos6-row16-rack10-host4":    "KODAMA-FCVS B2I-H3K-I2A-M4F-F6A-A2N",
	"chromeos6-row16-rack10-host2":    "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos6-row16-rack10-host3":    "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos6-row14-rack24-host16":   "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row10-rack14-host17":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row4-rack4-host15":     "ASUKA D25-A2B-L2N-Q4W-F8A-A5Y",
	"chromeos2-row8-rack7-host15":     "CAVE D25-A3A-A4E-476",
	"chromeos6-row13-rack2-host21":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row10-rack14-host15":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row12-rack5-host3":     "TREEYA B4C-B2C-C3C-D3L-E4F",
	"chromeos6-row12-rack5-host2":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack5-host1":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack5-host7":     "TREEYA B4C-B2C-C3C-D3L-E4F",
	"chromeos6-row12-rack5-host6":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack5-host5":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack5-host4":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack5-host9":     "TREEYA B4C-B2C-C3C-D3L-E4F",
	"chromeos6-row12-rack5-host8":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row19-rack21-host3":    "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos6-row19-rack21-host1":    "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos6-row14-rack11-host6":    "PHASER360 D4B-B2B-B4Q-R7P-52A-Y2C-A8N",
	"chromeos6-row14-rack11-host1":    "PHASER360 D4B-B3K-F4Q-H65-N2A-474",
	"chromeos6-row19-rack21-host5":    "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos1-row2-rack8-host1":      "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row14-rack11-host9":    "PHASER360 D4B-B2B-B4Q-R7P-52A-Y2C-A8N",
	"chromeos6-row14-rack11-host8":    "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos6-row13-rack4-host9":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack13-host13":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack13-host17":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack13-host19":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack4-host1":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack4-host7":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack4-host5":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row16-rack12-host4":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row10-rack21-host14":   "PHASER360 D4C-B3B-B4Q-C65-N2A-48P",
	"chromeos6-row11-rack3-host7":     "SONA C4B-A2D-C5V-O6W-O2U-A77",
	"chromeos6-row13-rack11-host3":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack11-host5":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row10-rack21-host18":   "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos6-row13-rack11-host7":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row1-rack16-host17":    "RELM D25-B3F-J4G-I6P",
	"chromeos6-row16-rack12-host7":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row14-rack18-host11":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row2-rack6-host1":      "SAMUS E25-H7M-G6R",
	"chromeos2-row6-rack5-host5":      "KEFKA D25-A4F-O8K-A2E-I2S",
	"chromeos6-row14-rack18-host17":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos15-row5-rack6-host2":     "MICKEY B25-I2B-A6A-A4Y",
	"chromeos6-row14-rack23-host11":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row14-rack23-host12":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row14-rack23-host13":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos15-row5-rack6-host6":     "PHASER D4B-A2I-B4Q-B2V-O5H",
	"chromeos6-row14-rack23-host15":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row14-rack23-host16":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos15-row14b-rack8-host11":  "LARS C25-G3A-K9Q-A33",
	"chromeos6-row16-rack9-host5":     "KODAMA-FCVS B2I-H3K-I2A-M4F-F6A-A2N",
	"chromeos6-row8-rack23-host1":     "JAX C3B-A4D-B4A-45W",
	"chromeos6-row10-rack3-host19":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack3-host18":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack3-host17":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack3-host15":    "TREEYA360 B4D-E2A-C3C-22C-I7Q-A4X",
	"chromeos6-row10-rack3-host13":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack3-host12":    "TREEYA360 B4B-B2A-C3C-W2T-I5Q-A2H",
	"chromeos6-row10-rack3-host11":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack3-host10":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row16-rack9-host4":     "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos15-row5-rack8-host4":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos15-row5-rack8-host1":     "CYAN TEST A-A 1829",
	"chromeos15-row5-rack8-host2":     "CYAN D25-C5F-M6A-A3N",
	"chromeos15-row5-rack8-host3":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos15-row4-rack6-host7":     "ELM D4A-C2A-W3A-A66",
	"chromeos6-row14-rack12-host11":   "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos6-row16-rack4-host16":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos4-row11-rack9-host19":    "CHELL C25-H5G-L4A-A9R",
	"chromeos6-row8-rack16-host8":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row16-rack4-host17":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row8-rack16-host2":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos2-row1-rack8-host1":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos6-row8-rack16-host1":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host6":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host7":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host4":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos4-row11-rack9-host17":    "CHELL C25-B5S-T4A-A6N",
	"chromeos6-row16-rack9-host20":    "KODAMA-FCVS B2I-I3K-I2C-K3J-F6A-A5W",
	"chromeos6-row14-rack18-host14":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos2-row1-rack8-host3":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos2-row2-rack8-host1":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos6-row13-rack9-host3":     "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack9-host1":     "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack9-host7":     "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack9-host5":     "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos4-row9-rack1-host17":     "TERRA D25-E4C-A2I-A6A-A6L",
	"chromeos6-row13-rack17-host9":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos15-row14b-rack9-host10":  "KIP D8A-G6I-O7Y-A32",
	"chromeos6-row13-rack12-host15":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos2-row8-rack6-host3":      "CAVE D25-A3C-E2E-433",
	"chromeos2-row8-rack6-host1":      "CAVE D25-A3C-E2E-433",
	"chromeos1-power-host4":           "BABYTIGER B5B-A2E-B3K-G5I-A6T",
	"chromeos2-row5-rack5-host21":     "TERRA D25-E4C-A2Y-A6A-A2J",
	"chromeos1-power-host1":           "MEEP C4B-A2D-B4K-W3B-O7S DEV",
	"chromeos6-row13-rack12-host19":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos1-power-host3":           "MIMROCK C4B-A2A-A4K-R4I-W6M DEV",
	"chromeos1-power-host2":           "NAUTILUS E6B-A2A-B6R-394-Q7I",
	"chromeos4-row8-rack4-host2":      "PAINE D25-C2B-J6A-A94",
	"chromeos6-row13-rack4-host19":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos4-row8-rack4-host1":      "PAINE D25-C2F-B6A-A8T",
	"chromeos6-row13-rack4-host15":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row14-rack11-host7":    "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos6-row13-rack4-host11":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row8-rack22-host21":    "JAX C3B-A4D-B4A-45W",
	"chromeos2-row6-rack7-host11":     "KEFKA D25-A4F-O2W-A2E-I9X",
	"chromeos6-row14-rack18-host6":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos15-row5-rack4-host1":     "MINNIE F25-R6E-Q5E-A3V",
	"chromeos6-row16-rack7-host20":    "DRATINI TEST 4583",
	"chromeos6-row19-rack21-host7":    "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos15-row3-rack6-host2":     "HELIOS TEST 0878",
	"chromeos15-row3-rack6-host3":     "HELIOS TEST 0878",
	"chromeos15-row3-rack6-host4":     "HELIOS TEST 0878",
	"chromeos15-row3-rack6-host5":     "ATLAS G8B-A5K-B4L-72H-446",
	"chromeos15-row5-rack5-host3":     "SENTRY C2Q-E2R-W8I-A7H",
	"chromeos15-row5-rack5-host2":     "MICKEY B25-I2B-A6A-A4Y",
	"chromeos6-row16-rack7-host5":     "DRAGONAIR-TMTX A2B-B3B-B3B-F4W-A7V",
	"chromeos6-row16-rack7-host4":     "DRAGONAIR-TMTX A2B-B3B-B3B-F4W-A7V",
	"chromeos6-row16-rack7-host7":     "DRATINI TEST 4583",
	"chromeos15-row5-rack4-host3":     "HANA D3A-D7G-A2A-E2Q-A3J",
	"chromeos6-row16-rack7-host1":     "DRAGONAIR-TMTX A2B-B3B-B3B-F4W-A7V",
	"chromeos15-row6-rack8-host6":     "CAROLINE C25-A7A-A2F-29Q-A67",
	"chromeos6-row10-rack3-host2":     "TREEYA360 B4D-E2A-C3C-22C-I7Q-A4X",
	"chromeos6-row10-rack3-host1":     "TREEYA360 B4D-E2A-C3C-22C-I7Q-A4X",
	"chromeos6-row10-rack3-host7":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row16-rack7-host8":     "DRATINI TEST 4583",
	"chromeos6-row10-rack3-host5":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row13-rack15-host13":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row12-rack6-host16":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack6-host17":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack6-host14":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row10-rack11-host2":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row12-rack6-host12":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row10-rack11-host4":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack11-host7":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack11-host6":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack11-host9":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack2-host2":     "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos15-row5-rack4-host7":     "TREEYA360-XFUX A3B-A2C-B3B-I5C-Y9O",
	"chromeos6-row19-rack21-host9":    "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos6-row12-rack6-host18":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack6-host19":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos15-row2-rack11-host4":    "CAROLINE C25-A6A-A2V-29A-A2P",
	"chromeos4-row10-rack11-host17":   "CHELL C25-H5S-L4A-A7T",
	"chromeos6-row10-rack13-host5":    "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row16-rack12-host11":   "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos2-row1-rack7-host11":     "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos3-row1-rack3-host4":      "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos4-row12-rack11-host1":    "CYAN D25-C5F-M6A-A3N",
	"chromeos6-row11-rack5-host3":     "SONA C4B-A2D-C5V-O6W-O2U-A77",
	"chromeos3-row1-rack3-host9":      "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos15-row6-rack8-host4":     "EVE D6B-A4E-D4H-F8N-P8A-A2N",
	"chromeos2-row1-rack7-host7":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos2-row1-rack7-host5":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos2-row1-rack7-host3":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos2-row1-rack7-host1":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos6-row13-rack13-host21":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack15-host17":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos15-row5-rack4-host2":     "PAINE D25-C2W-J6A-A2O",
	"chromeos6-row13-rack15-host15":   "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos15-row5-rack4-host4":     "BOB E25-A6A-A7I-E9Q-A4R",
	"chromeos15-row5-rack4-host5":     "KEFKA D25-A4F-O2W-A2E-I9X",
	"chromeos2-row1-rack7-host9":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos2-row8-rack7-host1":      "CAVE D25-A3C-E2E-433",
	"chromeos6-row10-rack11-host5":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos4-row10-rack11-host15":   "CHELL C25-H5G-L4A-A9R",
	"chromeos6-row14-rack20-host20":   "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos4-row10-rack11-host11":   "CHELL C25-B5S-T4A-A6N",
	"chromeos15-row2-rack10-host5":    "LEONA D4B-B5C-A3K-X6A-A4H",
	"chromeos4-row4-rack4-host9":      "JERRY E25-W3R-S2M-B4Q-A2F",
	"chromeos4-row12-rack11-host9":    "CYAN D25-C6N-M3A-A7J",
	"chromeos2-row5-rack4-host7":      "TERRA D25-E4C-A2I-A6A-A6L",
	"chromeos4-row10-rack11-host19":   "CHELL C25-B5S-T4A-A6N",
	"chromeos6-row13-rack6-host1":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos2-row2-rack7-host7":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos6-row13-rack10-host19":   "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos7-row1-rack1-host5":      "KOHAKU A3B-B3A-B3F-48X",
	"chromeos2-row2-rack7-host3":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos6-row13-rack10-host15":   "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos15-row3-rack6-host1":     "HELIOS TEST 0878",
	"chromeos2-row2-rack7-host9":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos6-row13-rack10-host13":   "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos15-row14b-rack10-host11": "SHYVANA C5B-A4G-C4Q-S24-A9U",
	"chromeos15-row14a-rack9-host10":  "KIP D6A-G4D-27Y-A4T",
	"chromeos15-row5-rack5-host5":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos2-row2-rack7-host1":      "WUKONG E6G-B7V-B2G-H5Q-A6W",
	"chromeos2-row8-rack10-host5":     "LARS C25-G3A-K9Q-A33",
	"chromeos2-row8-rack10-host6":     "LARS C25-G3A-K9Q-A33",
	"chromeos2-row8-rack10-host7":     "LARS C25-G3A-K9Q-A33",
	"chromeos1-row3-rack7-host4":      "BLOOG C4B-A2D-A4K-G8G-Y57",
	"chromeos6-row16-rack7-host6":     "DRAGONAIR-TMTX A2B-B3B-B3B-F4U-Q4T",
	"chromeos6-row13-rack6-host7":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row16-rack5-host20":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row13-rack14-host1":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack6-host9":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row8-rack15-host13":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack15-host12":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row13-rack14-host5":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row8-rack15-host14":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack15-host17":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack15-host16":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos15-row4-rack12-host5":    "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row8-rack15-host18":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos15-row4-rack12-host7":    "TREEYA360 B4C-D2C-C3C-M2D-Y7Q-A66",
	"chromeos15-row4-rack12-host1":    "JUNIPER-ZZCR A2B-A2B-B2B-E6S-M3C",
	"chromeos15-row4-rack12-host3":    "DRATINI TEST 4583",
	"chromeos15-row4-rack12-host2":    "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row13-rack12-host7":    "KRANE TEST 5417",
	"chromeos6-row13-rack18-host5":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack12-host5":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack12-host3":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack12-host1":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row8-rack22-host11":    "JAX C3B-A4D-B4A-45W",
	"chromeos6-row8-rack15-host10":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos15-row4-rack10-host4":    "HANA G7A-D7N-A6J-A2U-B2U-E5Q",
	"chromeos6-row13-rack11-host1":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row10-rack11-host8":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos2-row8-rack2-host15":     "SETZER D25-A2A-A9A-Y7B",
	"chromeos6-row10-rack6-host4":     "NOCTURNE D5B-A5F-C47-H6A-A87",
	"chromeos6-row10-rack6-host5":     "NOCTURNE D5B-A5F-C47-H6A-A87",
	"chromeos15-row4-rack5-host1":     "CANDY C2A-D4I-26A-A9J",
	"chromeos15-row4-rack5-host2":     "CANDY C6A-D4I-26A-A9F",
	"chromeos15-row4-rack5-host3":     "CANDY C6A-D4I-26A-A9F",
	"chromeos15-row4-rack5-host4":     "CANDY C8A-D6I-U4Q-A9Z",
	"chromeos15-row4-rack5-host5":     "CANDY C6A-D4I-26A-A9F",
	"chromeos15-row14a-rack8-host11":  "LARS C25-H3J-O9Q-A6U",
	"chromeos15-row4-rack5-host7":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos6-row12-rack6-host21":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row14-rack21-host20":   "BLUEBIRD C4B-A2D-C3K-H6A-A8O",
	"chromeos6-row12-rack6-host20":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row11-rack3-host13":    "SONA C4B-A2D-C5V-O6W-O2U-A77",
	"chromeos6-row14-rack19-host2":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos2-row8-rack9-host1":      "LARS C25-G3A-K9Q-A33",
	"chromeos4-row12-rack8-host21":    "CHELL C25-H5S-L4A-A7T",
	"chromeos2-row8-rack9-host2":      "LARS C25-G3A-K9Q-A33",
	"chromeos6-row12-rack6-host4":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack6-host5":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack6-host6":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack6-host7":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack6-host1":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack6-host2":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack6-host8":     "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row16-rack6-host4":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos2-row5-rack10-host3":     "LULU D25-H2I-D6W-Q73",
	"chromeos15-row3-rack8-host6":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos6-row16-rack3-host3":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row16-rack3-host2":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row16-rack3-host5":     "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row16-rack3-host4":     "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos6-row16-rack3-host7":     "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos15-row3-rack8-host1":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos6-row16-rack3-host9":     "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos15-row2-rack4-host6":     "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos1-row3-rack7-host1":      "BLOOG C4B-A2D-A4K-G8G-Y57",
	"chromeos1-row3-rack7-host3":      "BLOOG C4B-A2D-A4K-G8G-Y57",
	"chromeos15-row6-rack8-host7":     "CAROLINE C25-A6A-A2V-29A-A2P",
	"chromeos6-row16-rack6-host9":     "DRAGONAIR-TMTX A2B-B3B-B3B-F4W-A7V",
	"chromeos6-row8-rack8-host10":     "KASUMI C3B-A3D-D3K-W7I-A7R",
	"chromeos4-row9-rack2-host21":     "TERRA D25-E4C-A2I-A6A-A6L",
	"chromeos6-row10-rack21-host22":   "PHASER360 D4B-B2B-B4Q-R7P-52A-Y2C-A8N",
	"chromeos6-row10-rack21-host20":   "PHASER360 D4C-B3B-B4Q-C65-N2A-48P",
	"chromeos15-row5-rack6-host3":     "SENTRY C2Q-E2R-W8I-A7H",
	"chromeos6-row14-rack19-host11":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack19-host10":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row19-rack21-host17":   "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos6-row19-rack21-host15":   "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos15-row5-rack6-host1":     "SCARLET C6B-A2E-C3V-P2M-I7C",
	"chromeos6-row16-rack3-host19":    "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row16-rack3-host18":    "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row19-rack21-host11":   "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos2-row8-rack10-host1":     "LARS C25-G3A-K9Q-A33",
	"chromeos6-row16-rack3-host15":    "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row14-rack23-host14":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row16-rack3-host17":    "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row16-rack3-host16":    "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row16-rack3-host11":    "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row19-rack21-host19":   "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos6-row16-rack3-host12":    "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row16-rack4-host8":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack4-host9":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos15-row5-rack6-host4":     "ATLAS G8B-A5K-B4L-72H-446",
	"chromeos6-row16-rack4-host2":     "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row16-rack4-host3":     "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos15-row5-rack6-host5":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos6-row16-rack4-host6":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack4-host7":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack4-host4":     "GARG B2B-A3C-C2F-A2O-A4V",
	"chromeos6-row16-rack4-host5":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row14-rack23-host2":    "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row14-rack23-host3":    "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row14-rack23-host1":    "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row14-rack23-host6":    "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row16-rack4-host19":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack4-host14":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack4-host15":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row10-rack3-host20":    "TREEYA360 B4B-B2A-C3C-W2T-I5Q-A2H",
	"chromeos6-row14-rack23-host9":    "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row16-rack4-host10":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row16-rack4-host11":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos15-row4-rack6-host1":     "CANDY C3A-D4I-M6A-A5A",
	"chromeos6-row16-rack4-host13":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row14-rack24-host1":    "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row14-rack24-host3":    "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row14-rack24-host2":    "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row14-rack20-host19":   "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row14-rack24-host4":    "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos6-row14-rack24-host6":    "AKEMI-AOKF A3B-D2D-B3B-V3E-E72",
	"chromeos4-row8-rack7-host20":     "TERRA D25-E4D-A2I-A6A-A6S",
	"chromeos6-row14-rack20-host14":   "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row14-rack20-host17":   "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row14-rack20-host16":   "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row14-rack20-host11":   "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row14-rack20-host10":   "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row14-rack20-host13":   "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row14-rack12-host8":    "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos6-row14-rack12-host9":    "PHASER360 D4C-B3B-B4Q-C65-N2A-48P",
	"chromeos15-row5-rack5-host4":     "ATLAS G8B-A5K-B4L-72H-446",
	"chromeos6-row13-rack5-host11":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row14-rack12-host1":    "PHASER360 D4B-B2B-B4Q-R7P-52A-Y2C-A8N",
	"chromeos6-row14-rack12-host6":    "PHASER360 D4C-B3B-B4Q-C65-N2A-48P",
	"chromeos6-row14-rack12-host7":    "PHASER360 D4C-B2K-F4Q-R7P-52A-Y2B-A2Z",
	"chromeos6-row13-rack5-host13":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos15-row6a-rack12-host1a":  "SARIEN-MCOO 0-4-77-150 D4B-B4K-C4H-Y7A-A2I-A2A-A2D-A43",
	"chromeos6-row12-rack5-host17":    "TREEYA B4C-B2C-C3C-D3L-E4F",
	"chromeos6-row12-rack5-host16":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos15-row4-rack10-host5":    "DROID D2B-A6D-D23-T2M-A2L-A64",
	"chromeos6-row12-rack5-host14":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos6-row12-rack5-host13":    "TREEYA B4C-B2C-C3C-D3L-E4F",
	"chromeos6-row14-rack19-host8":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row12-rack5-host11":    "TREEYA B4C-B2C-C3C-D3L-E4F",
	"chromeos3-row1-rack1-host10":     "FALCO B2A-A7E-G4R",
	"chromeos6-row14-rack19-host5":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack19-host4":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack19-host7":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack19-host6":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack19-host1":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack19-host3":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row12-rack5-host18":    "TREEYA B4B-E2C-C3C-A8R-M8C",
	"chromeos4-row11-rack10-host7":    "CYAN D25-D5N-M6A-A5C",
	"chromeos15-row1-rack3-host6":     "SONA C4B-A2D-C5V-O6W-O2U-A77",
	"chromeos6-row4-rack6-host15":     "JERRY E25-W3R-S2M-B4Q-A2F",
	"chromeos6-row8-rack15-host7":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos15-row5-rack5-host6":     "PHASER D4B-A2I-B4Q-B2V-O5H",
	"chromeos6-row8-rack15-host6":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row16-rack9-host16":    "KODAMA-FCVS B2I-F3K-I2B-K4F-F6A-A5E",
	"chromeos6-row8-rack15-host20":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row13-rack17-host21":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row8-rack15-host22":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos7-row1-rack1-host10":     "KOHAKU A3B-B3A-B3F-48X",
	"chromeos6-row13-rack16-host11":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row10-rack12-host6":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row13-rack5-host7":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row10-rack12-host4":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack12-host5":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack12-host2":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row8-rack15-host3":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row16-rack12-host10":   "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row13-rack5-host1":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack9-host11":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row8-rack15-host2":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row10-rack21-host8":    "ORBATRIX D6B-B3D-O5P-25R-Q46",
	"chromeos6-row13-rack14-host3":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row10-rack12-host8":    "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row13-rack5-host9":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack3-host1":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack3-host3":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack3-host5":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack3-host7":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row8-rack15-host15":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row13-rack14-host7":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack7-host19":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack7-host17":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack7-host15":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack7-host13":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack7-host11":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack14-host9":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack20-host3":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack20-host5":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack20-host7":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack20-host9":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row11-rack3-host21":    "SONA C4B-A2D-C5V-O6W-O2U-A77",
	"chromeos15-row5-rack2-host7":     "ATLAS G8B-A5K-B4L-72H-446",
	"chromeos15-row5-rack2-host4":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos15-row5-rack2-host2":     "MIMROCK C4B-A2C-C4K-X32-W2E",
	"chromeos15-row5-rack2-host3":     "EVE D6B-A4E-D4H-F8N-P8A-A2N",
	"chromeos15-row5-rack2-host1":     "LIARA C5B-A3K-H56-U3Q-R6A-A7L",
	"chromeos6-row14-rack22-host13":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row14-rack22-host12":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row14-rack22-host11":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row14-rack22-host10":   "BLUEBIRD C4B-A2C-C3K-L6A-A6A",
	"chromeos6-row8-rack16-host21":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host20":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos15-row14a-rack3-host6":   "BLOOG C4B-A2D-A4K-G8G-Y57",
	"chromeos6-row14-rack22-host14":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos15-row14a-rack3-host8":   "PAINE D25-C2R-B6A-A6R",
	"chromeos6-row14-rack22-host19":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row14-rack22-host18":   "BLUEBIRD C4B-A2B-B3K-H6A-A95",
	"chromeos6-row10-rack9-host18":    "AKALI C5B-A4B-E3K-62Q-A8E",
	"chromeos6-row13-rack17-host5":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row8-rack15-host11":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row19-rack21-host13":   "KARMA C5B-B5B-G4V-23Y-A42",
	"chromeos6-row16-rack11-host8":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row13-rack3-host9":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos15-row5-rack1-host1":     "LIARA C5B-A3I-G56-W3R-Q6A-A9Q",
	"chromeos15-row5-rack1-host3":     "EVE D6B-A4E-D4H-F8N-P8A-A2N",
	"chromeos15-row5-rack1-host2":     "MIMROCK C4B-A2A-A4K-R4I-W6M",
	"chromeos15-row5-rack1-host5":     "KRANE-ZDKS C5B-A2B-C37-C3K-S2E",
	"chromeos15-row5-rack1-host4":     "BLOOGLET B2B-A3G-B2F-S8W-N4A-A7D",
	"chromeos15-row5-rack1-host6":     "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos4-row4-rack4-host10":     "JERRY E25-W3R-S2M-B4Q-A2F",
	"chromeos4-row4-rack4-host11":     "JERRY E25-W3R-S2M-B4Q-A2F",
	"chromeos4-row4-rack4-host12":     "JERRY E25-W3R-S2M-B4Q-A2F",
	"chromeos4-row4-rack4-host13":     "JERRY E25-W3R-S2M-B4Q-A2F",
	"chromeos4-row4-rack4-host14":     "JERRY E25-W3R-S2M-B4Q-A2F",
	"chromeos6-row16-rack5-host9":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos4-row4-rack4-host17":     "JERRY E25-Q2O-A4M-B6A-A36",
	"chromeos6-row13-rack6-host19":    "AKALI C5B-A4B-E3K-62Q-A8E",
	"chromeos6-row16-rack2-host11":    "GARG B2B-A2A-A2F-A5W-A66",
	"chromeos15-row6-rack9-host2":     "SAMUS E25-F6M-G6V",
	"chromeos15-row6-rack9-host3":     "SAMUS E25-H7M-G6R",
	"chromeos6-row13-rack6-host17":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack6-host11":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack6-host13":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row16-rack5-host2":     "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos2-row8-rack7-host2":      "CAVE D25-A3C-E2E-433",
	"chromeos6-row13-rack16-host9":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos2-row8-rack7-host6":      "CAVE D25-A3C-E2E-433",
	"chromeos2-row8-rack7-host5":      "CAVE D25-A3C-E2E-433",
	"chromeos6-row13-rack16-host3":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos4-row6-rack9-host18":     "CYAN D25-C7J-I4C-A64",
	"chromeos6-row13-rack16-host1":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack16-host7":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row10-rack11-host20":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack11-host21":   "HELIOS-YVRQ B4B-A3D-E3P-46R",
	"chromeos6-row10-rack14-host12":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack14-host13":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack14-host10":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack14-host11":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack14-host16":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row8-rack23-host19":    "JAX C3B-A4D-B4A-45W",
	"chromeos6-row10-rack14-host14":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row13-rack9-host15":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row10-rack14-host19":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos15-row14b-rack5-host2":   "NAUTILUS D5B-A3B-B5M-395-Q8B",
	"chromeos6-row14-rack18-host12":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack18-host13":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack18-host10":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row13-rack4-host21":    "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row14-rack18-host16":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row16-rack12-host1":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack12-host2":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack12-host3":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row14-rack18-host18":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack18-host19":   "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row16-rack12-host8":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row16-rack12-host9":    "GARG360 B2B-A2A-A2F-A5M-A7L",
	"chromeos6-row8-rack16-host9":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos15-row6-rack8-host2":     "EVE D6B-A4E-D4H-F8N-P8A-A2N",
	"chromeos15-row2-rack9-host7":     "BLOOGUARD C5B-A2E-C3F-V4J-T52",
	"chromeos6-row5-rack23-host19":    "AKALI360 C4B-A3A-C3K-P25-A6F",
	"chromeos15-row2-rack9-host3":     "CYAN D25-D4B-E6A-A3J",
	"chromeos6-row8-rack8-host2":      "KASUMI C3B-A3D-D3K-W7I-A7R",
	"chromeos4-row3-rack10-host4":     "MICKEY B25-I2B-A6A-A4Y",
	"chromeos6-row13-rack15-host9":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack20-host1":    "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack15-host7":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack15-host1":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row13-rack15-host3":    "KRANE-ZDKS B4B-A2B-C3V-B3K-S5W",
	"chromeos6-row14-rack20-host9":    "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos4-row11-rack9-host11":    "CHELL C25-B5S-T4A-A6N",
	"chromeos6-row14-rack20-host4":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack20-host6":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack20-host1":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack20-host3":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row14-rack20-host2":    "VORTININJA A2B-A4F-D2F-B47-Y8C",
	"chromeos6-row13-rack19-host19":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack7-host21":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row13-rack19-host13":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack19-host17":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row13-rack5-host3":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row13-rack16-host13":   "BARD C2B-A5D-D3P-M2Q-A7T",
	"chromeos6-row12-rack5-host15":    "TREEYA B4C-B2C-C3C-D3L-E4F",
	"chromeos4-row12-rack10-host9":    "CHELL C25-B5S-T4A-A6N",
	"chromeos6-row11-rack3-host15":    "SONA C4B-A2D-C5V-O6W-O2U-A77",
	"chromeos6-row8-rack16-host5":     "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos4-row4-rack10-host21":    "SPEEDY G25-W2F-Q2Y-A2J",
	"chromeos6-row13-rack2-host9":     "DROID C2B-A2A-E2S-R3K-I6N",
	"chromeos6-row16-rack11-host13":   "GARG360 B2B-A3B-D2F-A9I-A8M",
	"chromeos4-row5-rack5-host15":     "GANDOF D25-A4F-A5Q-A9K",
	"chromeos6-row16-rack4-host20":    "BLOOGLET B2B-A4D-B2F-K4T-N8A-A4L",
	"chromeos6-row10-rack13-host10":   "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack2-host21":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack2-host20":    "TREEYA360 B4B-E2E-C3C-I3S-Y4Q-A4T",
	"chromeos6-row10-rack2-host22":    "TREEYA360 B4D-E2A-C3C-22C-I7Q-A4X",
	"chromeos6-row14-rack21-host3":    "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos4-row12-rack11-host5":    "CYAN D25-C6N-M3A-A7J",
	"chromeos6-row10-rack14-host8":    "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row14-rack21-host4":    "KLED-QYGU A3B-A3B-B3F-74A-A52",
	"chromeos6-row13-rack9-host13":    "AKALI C5B-A4B-E3K-M4Q-A9L",
	"chromeos6-row10-rack14-host4":    "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack14-host5":    "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack14-host6":    "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos6-row10-rack14-host7":    "KOHAKU-JPZQ B4B-B3A-B3K-H8A-A4P",
	"chromeos15-row5-rack2-host6":     "HELIOS TEST 0878",
	"chromeos6-row8-rack16-host18":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host19":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host14":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host15":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host16":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host17":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host10":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host11":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host12":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
	"chromeos6-row8-rack16-host13":    "KINDRED-RKRB B4B-A5D-E3K-D7A-A5E",
}

func backfillHWID(ctx context.Context, s *gitstore.InventoryStore) (string, error) {
	HWIDKey := "HWID"
	for _, d := range s.Lab.GetDuts() {
		if looksLikeLabstation(d.GetCommon().GetHostname()) {
			continue
		}
		hostname := d.GetCommon().GetHostname()
		realHwID, ok := hostToHWID[hostname]
		hwid, err := getHWID(d)
		if err != nil {
			if !ok {
				continue
			}
			kv := inventory.KeyValue{
				Key:   &HWIDKey,
				Value: &realHwID,
			}
			d.GetCommon().Attributes = append(d.GetCommon().Attributes, &kv)
		}
		if hwid == "" {
			if !ok {
				continue
			}
			for _, item := range d.GetCommon().GetAttributes() {
				key := item.GetKey()
				if key == "HWID" {
					item.Value = &realHwID
				}
			}
		}
	}
	url, err := s.Commit(ctx, fmt.Sprintf("Backfill HWID"))
	if gitstore.IsEmptyErr(err) {
		return "no commit for empty diff", nil
	}
	if err != nil {
		return "", errors.Annotate(err, "fail to backfill HWID").Err()
	}
	return url, nil
}

func updateManufacturingConfig(ctx context.Context, configs map[string]*manufacturing.Config, s *gitstore.InventoryStore) (string, error) {
	for _, d := range s.Lab.GetDuts() {
		if looksLikeLabstation(d.GetCommon().GetHostname()) {
			continue
		}
		hwid, err := getHWID(d)
		if err != nil || hwid == "" {
			logging.Errorf(ctx, "missing HWID: %s", err)
			continue
		}
		c, ok := configs[hwid]
		if !ok {
			logging.Errorf(ctx, "non-existing HWID: %s (%s)", hwid, d.GetCommon().GetHostname())
			continue
		}
		l := d.GetCommon().GetLabels()
		if l.WifiChip == nil {
			l.WifiChip = new(string)
		}
		*l.WifiChip = c.GetWifiChip()
	}
	url := ""
	//url, err := s.Commit(ctx, fmt.Sprintf("Update manufacturing config"))
	//if gitstore.IsEmptyErr(err) {
	//	return "no commit for empty diff", nil
	//}
	//if err != nil {
	//	return "", errors.Annotate(err, "fail to update manufacturing config").Err()
	//}
	return url, nil
}

func getHWID(dut *inventory.DeviceUnderTest) (string, error) {
	attrs := dut.GetCommon().GetAttributes()
	if len(attrs) == 0 {
		return "", fmt.Errorf("attributes for dut with hostname (%s) is unexpectedly empty", dut.GetCommon().GetHostname())
	}
	for _, item := range attrs {
		key := item.GetKey()
		value := item.GetValue()
		if key == "HWID" {
			return value, nil
		}
	}
	return "", fmt.Errorf("no \"HWID\" attribute for hostname (%s)", dut.GetCommon().GetHostname())
}

// UpdateDeviceConfig implements updating device config to inventory.
func (is *ServerImpl) UpdateDeviceConfig(ctx context.Context, req *fleet.UpdateDeviceConfigRequest) (resp *fleet.UpdateDeviceConfigResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	cfg := config.Get(ctx).Inventory
	gitilesC, err := is.newGitilesClient(ctx, cfg.GitilesHost)
	if err != nil {
		return nil, errors.Annotate(err, "fail to update device config").Err()
	}
	deviceConfigs, err := GetDeviceConfig(ctx, gitilesC)
	if err != nil {
		return nil, errors.Annotate(err, "fail to fetch device configs").Err()
	}
	err = SaveDeviceConfig(ctx, deviceConfigs)
	if err != nil {
		return nil, errors.Annotate(err, "fail to save device config to datastore").Err()
	}
	store, err := is.newStore(ctx)
	if err != nil {
		return nil, err
	}
	if err := store.Refresh(ctx); err != nil {
		return nil, errors.Annotate(err, "fail to refresh inventory store").Err()
	}
	url, err := updateDeviceConfig(ctx, deviceConfigs, store)
	if err != nil {
		return nil, err
	}
	logging.Infof(ctx, "successfully update device config: %s", url)

	return &fleet.UpdateDeviceConfigResponse{}, nil
}

func updateDeviceConfig(ctx context.Context, deviceConfigs map[string]*device.Config, s *gitstore.InventoryStore) (string, error) {
	for _, d := range s.Lab.GetDuts() {
		c := d.GetCommon()
		dcID := getIDForInventoryLabels(ctx, c.GetLabels())
		standardDC, ok := deviceConfigs[dcID]
		if !ok {
			continue
		}
		inventory.ConvertDeviceConfig(standardDC, c)
	}
	url, err := s.Commit(ctx, fmt.Sprintf("Update device config"))
	if gitstore.IsEmptyErr(err) {
		return "no commit for empty diff", nil
	}
	if err != nil {
		return "", errors.Annotate(err, "fail to update device config").Err()
	}
	return url, nil
}

// UpdateDutLabels implements the method from fleet.InventoryServer interface.
func (is *ServerImpl) UpdateDutLabels(ctx context.Context, req *fleet.UpdateDutLabelsRequest) (resp *fleet.UpdateDutLabelsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	req2, err := unpackUpdateDutLabelsRequest(req)
	if UpdateDCAndCheckIfSkipLabelUpdate(ctx, req2) {
		logging.Infof(ctx, "skip label update if there's no difference except device config between old and new labels")
		return &fleet.UpdateDutLabelsResponse{}, nil
	}
	is.initUpdateLimiterOnce(ctx)
	if !is.updateLimiter.TryRequest() {
		return nil, status.Error(codes.Unavailable, "update is rate limited")
	}
	if err != nil {
		return nil, err
	}
	store, err := is.newStore(ctx)
	if err != nil {
		return nil, err
	}
	err = retry.Retry(
		ctx,
		transientErrorRetries(),
		func() error {
			var err2 error
			resp, err2 = updateDutLabels(ctx, store, req2)
			return err2
		},
		retry.LogCallback(ctx, "updateDutLabels"),
	)
	return resp, err
}

func validateBatchUpdateDutsRequest(req *fleet.BatchUpdateDutsRequest) error {
	if len(req.GetDutProperties()) == 0 {
		return errors.New("must specify at least dut property for one host")
	}

	if len(req.GetHostnames()) > 0 {
		return errors.New("'hostnames' field in BatchUpdateRequest is deprecated, please update skylab tool")
	}

	if req.GetPool() != "" {
		return errors.New("'pool' field in BatchUpdateRequest is deprecated, please update skylab tool")
	}
	return nil
}

// BatchUpdateDuts implements the method from fleet.InventoryServer interface.
func (is *ServerImpl) BatchUpdateDuts(ctx context.Context, req *fleet.BatchUpdateDutsRequest) (resp *fleet.BatchUpdateDutsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	if err := validateBatchUpdateDutsRequest(req); err != nil {
		return nil, errors.Annotate(err, "invalid BatchUpdateDutsRequest").Err()
	}

	duts := req.GetDutProperties()
	hostnameToProperty := make(map[string]*fleet.DutProperty, len(duts))
	for _, d := range duts {
		hostnameToProperty[d.GetHostname()] = d
	}

	store, err := is.newStore(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "BatchUpdateDuts").Err()
	}
	if err := store.Refresh(ctx); err != nil {
		return nil, errors.Annotate(err, "BatchUpdateDuts").Err()
	}

	for _, d := range store.Lab.GetDuts() {
		hostname := d.GetCommon().GetHostname()
		if hostname == "" {
			logging.Infof(ctx, "empty hostname for dut %#v", d)
			continue
		}
		if dp, ok := hostnameToProperty[hostname]; ok {
			pool := dp.GetPool()
			if pool == "" {
				logging.Infof(ctx, "skip pool update for host %s as no pool is passed in", hostname)
			} else {
				assignPool(d, pool)
			}
			rpm := dp.GetRpm()
			if rpm == nil {
				logging.Infof(ctx, "skip rpm update for host %s as no rpm is passed in", hostname)
			} else {
				assignRpm(d, rpm)
			}
		}
	}

	url, err := store.Commit(ctx, "Batch update DUT labels")
	if gitstore.IsEmptyErr(err) {
		logging.Infof(ctx, "no updates, so nothing to commit")
		return &fleet.BatchUpdateDutsResponse{}, nil
	}
	if err != nil {
		logging.Infof(ctx, "commit failure: %v", err)
		return nil, errors.Annotate(err, "BatchUpdateDuts").Err()
	}

	return &fleet.BatchUpdateDutsResponse{
		Url: url,
	}, nil
}

// Assign pool to a single device.
func assignPool(d *inventory.DeviceUnderTest, pool string) {
	cp, ok := inventory.SchedulableLabels_DUTPool_value[pool]
	if ok {
		d.GetCommon().GetLabels().CriticalPools = []inventory.SchedulableLabels_DUTPool{inventory.SchedulableLabels_DUTPool(cp)}
		d.GetCommon().GetLabels().SelfServePools = nil
	} else {
		d.GetCommon().GetLabels().CriticalPools = nil
		d.GetCommon().GetLabels().SelfServePools = []string{pool}
	}
}

// Assign rpm info to a single device.
func assignRpm(d *inventory.DeviceUnderTest, rpm *fleet.DutProperty_Rpm) {
	attrs := d.GetCommon().GetAttributes()
	attrs = setOrAppend(attrs, "powerunit_hostname", rpm.GetPowerunitHostname())
	attrs = setOrAppend(attrs, "powerunit_outlet", rpm.GetPowerunitOutlet())
	d.GetCommon().Attributes = attrs
}

func setOrAppend(attrs []*inventory.KeyValue, key string, value string) []*inventory.KeyValue {
	for _, att := range attrs {
		if att.GetKey() == key {
			att.Value = &value
			return attrs
		}
	}
	attrs = append(attrs, &inventory.KeyValue{
		Key:   &key,
		Value: &value,
	})
	return attrs
}

// PushInventoryToQueen implements the method from fleet.InventoryServer interface.
func (is *ServerImpl) PushInventoryToQueen(ctx context.Context, req *fleet.PushInventoryToQueenRequest) (resp *fleet.PushInventoryToQueenResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	cfg := config.Get(ctx).Inventory
	if cfg.QueenService == "" {
		return &fleet.PushInventoryToQueenResponse{}, nil
	}
	e, err := dronecfg.Get(ctx, queenDroneName(cfg.Environment))
	if err != nil {
		return nil, err
	}
	duts := make([]string, len(e.DUTs))
	for i, d := range e.DUTs {
		duts[i] = d.Hostname
	}

	ts, err := auth.GetTokenSource(ctx, auth.AsSelf)
	if err != nil {
		return nil, err
	}
	h := oauth2.NewClient(ctx, ts)
	c := api.NewInventoryProviderPRPCClient(&prpc.Client{
		C:    h,
		Host: cfg.QueenService,
	})
	logging.Debugf(ctx, "DUTs to declare: %#v", duts)
	_, err = c.DeclareDuts(ctx, &api.DeclareDutsRequest{Duts: duts})
	if err != nil {
		return nil, err
	}
	return &fleet.PushInventoryToQueenResponse{}, nil
}

// queenDroneName returns the name of the fake drone whose DUTs should
// be pushed to the drone queen service.
func queenDroneName(env string) string {
	return queenDronePrefix + env
}

const queenDronePrefix = "drone-queen-"

// UpdateDCAndCheckIfSkipLabelUpdate updates DUT labels with cached device config and checks if skipping DUT label update.
func UpdateDCAndCheckIfSkipLabelUpdate(ctx context.Context, req updateDutLabelsRequest) bool {
	logging.Infof(ctx, "checking lables for dut ID: %s", req.dutID)
	logging.Infof(ctx, "labels before update: %s", req.oldLabels.String())
	logging.Infof(ctx, "labels after update: %s", req.labels.String())
	logging.Infof(ctx, "comparison between old and new: \n%s", pretty.Compare(req.oldLabels, req.labels))
	if req.oldLabels.String() == "" {
		logging.Warningf(ctx, "old labels hasn't been set, won't skip update")
		return false
	}
	if getIDForInventoryLabels(ctx, req.labels) != getIDForInventoryLabels(ctx, req.oldLabels) {
		logging.Warningf(ctx, "inconsistent device config ID, won't skip update")
		return false
	}
	if err := UpdateLabelsWithDeviceConfig(ctx, req.labels); err != nil {
		logging.Warningf(ctx, "fail to sync device config for new labels %s", req.labels.String())
	}
	if err := UpdateLabelsWithDeviceConfig(ctx, req.oldLabels); err != nil {
		logging.Warningf(ctx, "fail to sync device config for old labels %s", req.oldLabels.String())
	}
	if proto.Equal(req.oldLabels, req.labels) {
		logging.Infof(ctx, "no difference between old and new labels except device config")
		return true
	}
	logging.Infof(ctx, "device config differ between old and new labels, won't skip update")
	return false
}

// DumpStableVersionToDatastore takes stable version info from the git repo where it lives
// and dumps it to datastore
func (is *ServerImpl) DumpStableVersionToDatastore(ctx context.Context, in *fleet.DumpStableVersionToDatastoreRequest) (*fleet.DumpStableVersionToDatastoreResponse, error) {
	client, err := is.newStableVersionGitClient(ctx)
	if err != nil {
		logging.Errorf(ctx, "get git client: %s", err)
		return nil, errors.Annotate(err, "get git client").Err()
	}
	return dumpStableVersionToDatastoreImpl(ctx, client.GetFile)
}

// dumpStableVersionToDatastoreImpl takes some way of getting a file and a context and writes to datastore
func dumpStableVersionToDatastoreImpl(ctx context.Context, getFile func(context.Context, string) (string, error)) (*fleet.DumpStableVersionToDatastoreResponse, error) {
	contents, err := getFile(ctx, config.Get(ctx).StableVersionConfig.StableVersionDataPath)
	if err != nil {
		logging.Errorf(ctx, "fetch file: %s", err)
		return nil, errors.Annotate(err, "fetch file").Err()
	}
	stableVersions, err := parseStableVersions(contents)
	if err != nil {
		logging.Errorf(ctx, "parse json: %s", err)
		return nil, errors.Annotate(err, "parse json").Err()
	}
	m := getStableVersionRecords(ctx, stableVersions)
	merr := errors.NewMultiError()
	if err := dataSV.PutManyCrosStableVersion(ctx, m.cros); err != nil {
		merr = append(merr, errors.Annotate(err, "put cros stable version").Err())
	}
	if err := dataSV.PutManyFirmwareStableVersion(ctx, m.firmware); err != nil {
		merr = append(merr, errors.Annotate(err, "put firmware stable version").Err())
	}
	if err := dataSV.PutManyFaftStableVersion(ctx, m.faft); err != nil {
		merr = append(merr, errors.Annotate(err, "put firmware stable version").Err())
	}
	if len(merr) != 0 {
		logging.Errorf(ctx, "error writing stable versions: %s", merr)
		return nil, merr
	}
	logging.Infof(ctx, "successfully wrote stable versions")
	return &fleet.DumpStableVersionToDatastoreResponse{}, nil
}

// initUpdateLimiterOnce initializes the updateLimiter.  This should
// be called before using updateLimiter always.
func (is *ServerImpl) initUpdateLimiterOnce(ctx context.Context) {
	is.updateLimiterOnce.Do(func() {
		is.updateLimiter.limitPerPeriod = int(config.Get(ctx).Inventory.UpdateLimitPerMinute)
		is.updateLimiter.period = time.Minute
	})
}

func unpackUpdateDutLabelsRequest(req *fleet.UpdateDutLabelsRequest) (updateDutLabelsRequest, error) {
	req2 := updateDutLabelsRequest{
		dutID:     req.GetDutId(),
		reason:    req.GetReason(),
		labels:    &inventory.SchedulableLabels{},
		oldLabels: &inventory.SchedulableLabels{},
	}
	if err := proto.Unmarshal(req.GetLabels(), req2.labels); err != nil {
		return updateDutLabelsRequest{}, err
	}
	if err := proto.Unmarshal(req.GetOldLabels(), req2.oldLabels); err != nil {
		return updateDutLabelsRequest{}, err
	}
	// Discard unknown labels to not break the inventory schema.
	proto.DiscardUnknown(req2.labels)
	proto.DiscardUnknown(req2.oldLabels)
	return req2, nil
}

type updateDutLabelsRequest struct {
	dutID     string
	labels    *inventory.SchedulableLabels
	reason    string
	oldLabels *inventory.SchedulableLabels
}

func updateDutLabels(ctx context.Context, s *gitstore.InventoryStore, req updateDutLabelsRequest) (*fleet.UpdateDutLabelsResponse, error) {
	var resp fleet.UpdateDutLabelsResponse
	if err := s.Refresh(ctx); err != nil {
		return nil, errors.Annotate(err, "updateDutLabels").Err()
	}

	dut, ok := getDUTByID(s.Lab, req.dutID)
	if !ok {
		return nil, errors.Reason("updateDutLabels: no DUT found").Err()
	}
	c := dut.GetCommon()
	// Repair should not change pool labels.
	req.labels.CriticalPools = c.Labels.CriticalPools
	req.labels.SelfServePools = c.Labels.SelfServePools
	c.Labels = req.labels
	url, err := s.Commit(ctx, fmt.Sprintf("Update DUT labels for %s", req.reason))
	if gitstore.IsEmptyErr(err) {
		return &resp, nil
	}
	if err != nil {
		return nil, errors.Annotate(err, "updateDutLabels").Err()
	}
	resp.Url = url

	return &resp, nil
}

func getDUTByID(lab *inventory.Lab, id string) (*inventory.DeviceUnderTest, bool) {
	for _, d := range lab.GetDuts() {
		if d.GetCommon().GetId() == id {
			return d, true
		}
	}
	return nil, false
}

func mapHostnameToDUTs(duts []*inventory.DeviceUnderTest) map[string]*inventory.DeviceUnderTest {
	m := make(map[string]*inventory.DeviceUnderTest)
	for _, d := range duts {
		m[d.GetCommon().GetHostname()] = d
	}
	return m
}

func parseStableVersions(contents string) (*lab_platform.StableVersions, error) {
	var stableVersions lab_platform.StableVersions
	if err := jsonpb.Unmarshal(strings.NewReader(contents), &stableVersions); err != nil {
		return nil, errors.Annotate(err, "unmarshal stableversions json").Err()
	}
	return &stableVersions, nil
}

// getStableVersionRecords takes a StableVersions proto and produces a structure containing maps from
// key names (buildTarget or buildTarget+model) to stable version strings
func getStableVersionRecords(ctx context.Context, stableVersions *lab_platform.StableVersions) getStableVersionRecordsResult {
	cros := make(map[string]string)
	faft := make(map[string]string)
	firmware := make(map[string]string)
	for _, item := range stableVersions.GetCros() {
		buildTarget := item.GetKey().GetBuildTarget().GetName()
		version := item.GetVersion()
		cros[buildTarget] = version
	}
	for _, item := range stableVersions.GetFirmware() {
		buildTarget := item.GetKey().GetBuildTarget().GetName()
		model := item.GetKey().GetModelId().GetValue()
		version := item.GetVersion()
		key, err := sv.JoinBuildTargetModel(buildTarget, model)
		if err != nil {
			logging.Infof(ctx, "buildTarget and/or model contains invalid sequence: %s", err)
			continue
		}
		firmware[key] = version
	}
	for _, item := range stableVersions.GetFaft() {
		buildTarget := item.GetKey().GetBuildTarget().GetName()
		model := item.GetKey().GetModelId().GetValue()
		version := item.GetVersion()
		key, err := sv.JoinBuildTargetModel(buildTarget, model)
		if err != nil {
			logging.Infof(ctx, "buildTarget and/or model contains invalid sequence: %s", err)
			continue
		}
		faft[key] = version
	}
	return getStableVersionRecordsResult{
		cros:     cros,
		faft:     faft,
		firmware: firmware,
	}
}

func getAuthenticatedHTTPClient(ctx context.Context) (*http.Client, error) {
	transport, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(authclient.OAuthScopeEmail, gitilesApi.OAuthScope))
	if err != nil {
		return nil, errors.Annotate(err, "new authenticated http client").Err()
	}
	return &http.Client{Transport: transport}, nil
}

func getStableVersionGitClient(ctx context.Context, hc *http.Client) (git.ClientInterface, error) {
	cfg := config.Get(ctx)
	s := cfg.StableVersionConfig
	if s == nil {
		return nil, fmt.Errorf("DumpStableVersionToDatastore: app config does not have StableVersionConfig")
	}
	client, err := git.NewClient(ctx, hc, s.GerritHost, s.GitilesHost, s.Project, s.Branch)
	if err != nil {
		return nil, errors.Annotate(err, "get git client").Err()
	}
	return client, nil
}
