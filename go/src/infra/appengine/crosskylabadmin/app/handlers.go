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

package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware/standard"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/data/rand/mathrand"
	"go.chromium.org/luci/common/data/strpair"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/discovery"
	"go.chromium.org/luci/grpc/grpcmon"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/router"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/appengine/crosskylabadmin/api/fleet/v1"
)

// These are app-wide constants related to the Swarming setup of ChromeOS Skylab.
// TODO(pprabhu): Use luci-config for these configuration options.
const (
	// luci-auth group controlling access to admin app APIs.
	accessGroup = "chromeos-skylab-bot-fleet-access"
	// Swarming instance hosting skylab bots.
	swarmingInstance = "chrome-swarming.appspot.com"
	// Swarming bot pool containing skylab bots.
	swarmingBotPool = "ChromeOSSkylab"
)

const (
	dutIDDimensionKey = "dut_id"
	botSummaryKind    = "fleetBotSummary"
)

type trackerServerImpl struct {
	// Tests should override swarmingClientHook to return a fake SwarmingClient.
	// If nil, a real SwarmingClient will be used.
	swarmingClientHook func(c context.Context, host string) (SwarmingClient, error)
}

// swarmingClient is a factory function for creating a SwarmingClient. All trackerServerImpl methods
// should use swarmingClient to obtain a SwarmingClient.
func (tsi *trackerServerImpl) swarmingClient(c context.Context, host string) (SwarmingClient, error) {
	if tsi.swarmingClientHook != nil {
		return tsi.swarmingClientHook(c, host)
	}
	return NewSwarmingClient(c, host)
}

// botSummaryEntity is a datastore entity that stores the fleet.BotSummary in
// JSON format.
type botSummaryEntity struct {
	_kind string `gae:"$kind,fleetBotSummary"`
	// Swarming bot's dut_id dimension.
	DutID string `gae:"$id"`
	// Data is the json serialized fleet.BotSummary
	Data []byte `gae:",noindex"`
}

// decode deserializes the json serialized BotSummary in botSummaryEntity into
// a new fleet.BotSummary object.
func (bse *botSummaryEntity) decode(c context.Context) (*fleet.BotSummary, error) {
	dest := &fleet.BotSummary{}
	err := json.NewDecoder(bytes.NewReader(bse.Data)).Decode(dest)
	if err != nil {
		return nil, errors.Annotate(err, "failed to decode botSummaryEntity %s", bse.DutID).Err()
	}
	return dest, nil
}

// RefreshBots implements the fleet.Tracker.RefreshBots() method.
// This function returns a prpc error on failure.
func (tsi *trackerServerImpl) RefreshBots(c context.Context, req *fleet.RefreshBotsRequest) (*fleet.RefreshBotsResponse, error) {
	resp, err := tsi.refreshBotsImpl(c, req)
	if err != nil {
		return resp, status.Errorf(codes.Internal, err.Error())
	}
	return resp, nil
}

func (tsi *trackerServerImpl) refreshBotsImpl(c context.Context, req *fleet.RefreshBotsRequest) (*fleet.RefreshBotsResponse, errors.MultiError) {
	client, err := tsi.swarmingClient(c, swarmingInstance)
	if err != nil {
		err = errors.Annotate(err, "failed to refresh bots").Err()
		return nil, errors.NewMultiError(err)
	}

	var merr errors.MultiError
	var updated []string
	if len(req.Selectors) == 0 {
		// No selectors => select all bots
		dims := make(strpair.Map)
		botList, err := client.ListAliveBotsInPool(swarmingBotPool, dims)
		if err != nil {
			err = errors.Annotate(err, "failed to refresh bots in pool %s", swarmingBotPool).Err()
			return nil, errors.NewMultiError(err)
		}
		updated, merr = insertBotSummary(c, botList)

	} else {
		for _, s := range req.Selectors {
			dims := strpair.Map{
				dutIDDimensionKey: []string{s.DutID},
			}
			botList, err := client.ListAliveBotsInPool(swarmingBotPool, dims)
			if err != nil {
				merr = append(merr, errors.Annotate(err, "failed to refresh bots in pool %s with dimensions %s", swarmingBotPool, dims).Err())
			}
			iupdated, imerr := insertBotSummary(c, botList)
			updated = append(updated, iupdated...)
			merr = append(merr, imerr...)
		}
	}
	if merr.First() != nil {
		return nil, merr
	}
	return &fleet.RefreshBotsResponse{
		DutIDs: updated,
	}, nil
}

// RefreshBots implements the fleet.Tracker.SummarizeBots() method.
// This function returns a prpc error on failure.
func (tsi *trackerServerImpl) SummarizeBots(c context.Context, req *fleet.SummarizeBotsRequest) (*fleet.SummarizeBotsResponse, error) {
	resp, err := tsi.summarizeBotsImpl(c, req)
	if err != nil {
		return resp, status.Errorf(codes.Internal, err.Error())
	}
	return resp, nil
}

func (tsi *trackerServerImpl) summarizeBotsImpl(c context.Context, req *fleet.SummarizeBotsRequest) (*fleet.SummarizeBotsResponse, errors.MultiError) {
	var bss []*fleet.BotSummary
	var warnings []string
	var merr errors.MultiError
	if len(req.Selectors) == 0 {
		var bses []*botSummaryEntity
		q := datastore.NewQuery(botSummaryKind)
		merr = append(merr, datastore.GetAll(c, q, &bses))
		for _, bse := range bses {
			bs, err := bse.decode(c)
			if err != nil {
				merr = append(merr, err)
				continue
			}
			// Sanity check that returned bots at least have a dut_id.
			if bs.DutID == "" {
				warnings = append(warnings, fmt.Sprintf("found a corrupted bot %#v", bs))
				continue
			}
			bss = append(bss, bs)
		}
	} else {
		for _, s := range req.Selectors {
			bse := botSummaryEntity{
				DutID: s.DutID,
			}
			err := datastore.Get(c, &bse)
			if err != nil {
				merr = append(merr, err)
				continue
			}
			bs, err := bse.decode(c)
			if err != nil {
				merr = append(merr, err)
				continue
			}
			bss = append(bss, bs)
		}
	}
	if merr.First() != nil {
		return nil, merr
	}
	return &fleet.SummarizeBotsResponse{
		Bots:     bss,
		Warnings: warnings,
	}, nil
}

// insertBotSummary inserts the Swarming bots contained in botList into
// datastore as botSummaryEntity structs.
// insertBotSummary returns the dut_id of bots inserted.
func insertBotSummary(c context.Context, botList *swarming.SwarmingRpcsBotList) ([]string, errors.MultiError) {
	var updated []string
	var errs errors.MultiError
	for _, bi := range botList.Items {
		dutID, err := dutIDFromBotInfo(bi)
		if err != nil {
			errs = append(errs, errors.Annotate(err, "failed to insert BotSummary for bot %s", bi.BotId).Err())
			continue
		}
		data, err := json.Marshal(fleet.BotSummary{
			DutID: dutID,
		})
		if err != nil {
			errs = append(errs, errors.Annotate(err, "failed to insert BotSummary for dut %s", dutID).Err())
			continue
		}

		err = datastore.Put(c, &botSummaryEntity{
			DutID: dutID,
			Data:  data,
		})
		if err != nil {
			errs = append(errs, errors.Annotate(err, "failed to insert BotSummary for dut %s", dutID).Err())
		}
		updated = append(updated, dutID)
	}
	return updated, errs
}

func dutIDFromBotInfo(bi *swarming.SwarmingRpcsBotInfo) (string, error) {
	for _, dim := range bi.Dimensions {
		if dim.Key == dutIDDimensionKey {
			switch len(dim.Value) {
			case 1:
				return dim.Value[0], nil
			case 0:
				return "", fmt.Errorf("no value for dimension %s", dutIDDimensionKey)
			default:
				return "", fmt.Errorf("multiple values for dimension %s", dutIDDimensionKey)
			}
		}
	}
	return "", fmt.Errorf("failed to find dimension %s", dutIDDimensionKey)
}

// checkAccess verifies that the request is from an authenticated user who has access to
// this app. All servers should use checkAccess as a Prelude while handling requests.
func checkAccess(c context.Context, _ string, _ proto.Message) (context.Context, error) {
	switch allow, err := auth.IsMember(c, accessGroup); {
	case err != nil:
		return nil, status.Errorf(codes.Internal, "can't check ACL - %s", err)
	case !allow:
		return nil, status.Errorf(codes.NotFound, "not found")
	}
	return c, nil
}

func init() {
	// Dev server likes to restart a lot, and upon a restart math/rand seed is
	// always set to 1, resulting in lots of presumably "random" IDs not being
	// very random. Seed it with real randomness.
	mathrand.SeedRandomly()

	r := router.New()
	mwBase := standard.Base()
	mwAuthenticated := mwBase.Extend(
		auth.Authenticate(
			server.UsersAPIAuthMethod{},
			&server.OAuth2Method{Scopes: []string{server.EmailScope}},
		),
	)

	// Install auth, config and tsmon handlers.
	standard.InstallHandlers(r)

	api := prpc.Server{
		UnaryServerInterceptor: grpcmon.NewUnaryServerInterceptor(grpcutil.NewUnaryServerPanicCatcher(nil)),
	}
	fleet.RegisterTrackerServer(&api, &fleet.DecoratedTracker{
		Service: &trackerServerImpl{},
		Prelude: checkAccess,
	})

	discovery.Enable(&api)
	api.InstallHandlers(r, mwAuthenticated)
	http.DefaultServeMux.Handle("/", r)
}
