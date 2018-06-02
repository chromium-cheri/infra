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

// trackerServerImpl implements the fleet.TrakerServer interface.
type trackerServerImpl struct {
	// swarmingClientHook provides a way to override the swarming client bindings.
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

const (
	dutIDDimensionKey = "dut_id"
	botSummaryKind    = "fleetBotSummary"
)

// RefreshBots implements the fleet.Tracker.RefreshBots() method.
// This function returns a prpc error on failure.
func (tsi *trackerServerImpl) RefreshBots(c context.Context, req *fleet.RefreshBotsRequest) (*fleet.RefreshBotsResponse, error) {
	client, err := tsi.swarmingClient(c, swarmingInstance)
	if err != nil {
		err = errors.Annotate(err, "failed to refresh bots").Err()
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	resp, err := refreshBotsImpl(c, client, req)
	if err != nil {
		return resp, status.Errorf(codes.Internal, err.Error())
	}
	return resp, nil
}

// RefreshBots implements the fleet.Tracker.SummarizeBots() method.
// This function returns a prpc error on failure.
func (tsi *trackerServerImpl) SummarizeBots(c context.Context, req *fleet.SummarizeBotsRequest) (*fleet.SummarizeBotsResponse, error) {
	resp, err := summarizeBotsImpl(c, req)
	if err != nil {
		return resp, status.Errorf(codes.Internal, err.Error())
	}
	return resp, nil
}

func refreshBotsImpl(c context.Context, sc SwarmingClient, req *fleet.RefreshBotsRequest) (*fleet.RefreshBotsResponse, error) {
	if len(req.Selectors) == 0 {
		return refreshBotsImplUnfiltered(c, sc)
	}
	return refreshBotsImplFiltered(c, sc, req.Selectors)
}

func refreshBotsImplUnfiltered(c context.Context, sc SwarmingClient) (*fleet.RefreshBotsResponse, error) {
	dims := make(strpair.Map)
	botList, err := sc.ListAliveBotsInPool(swarmingBotPool, dims)
	if err != nil {
		return nil, errors.Annotate(err, "failed to refresh bots in pool %s", swarmingBotPool).Err()
	}
	updated, err := insertBotSummary(c, botList)
	if err != nil {
		return nil, errors.Annotate(err, "failed to refresh bots in pool %s", swarmingBotPool).Err()
	}
	return &fleet.RefreshBotsResponse{
		DutIds: updated,
	}, nil
}

func refreshBotsImplFiltered(c context.Context, sc SwarmingClient, sels []*fleet.BotSelector) (*fleet.RefreshBotsResponse, error) {
	// preallocate to speed up repeated appends.
	// For now, each selector can only yield 0 or 1 bot to update.
	updated := make([]string, 0, len(sels))
	for _, s := range sels {
		dims := strpair.Map{
			dutIDDimensionKey: []string{s.DutId},
		}
		botList, err := sc.ListAliveBotsInPool(swarmingBotPool, dims)
		if err != nil {
			return nil, errors.Annotate(err, "failed to refresh bots in pool %s with dimensions %s", swarmingBotPool, dims).Err()
		}
		update, err := insertBotSummary(c, botList)
		if err != nil {
			return nil, errors.Annotate(err, "failed to refresh bots in pool %s with dimensions %s", swarmingBotPool, dims).Err()
		}
		updated = append(updated, update...)
	}
	return &fleet.RefreshBotsResponse{
		DutIds: updated,
	}, nil
}

// insertBotSummary inserts the Swarming bots contained in botList into
// datastore as botSummaryEntity structs.
// insertBotSummary returns the dut_ids of bots inserted.
func insertBotSummary(c context.Context, botList *swarming.SwarmingRpcsBotList) ([]string, error) {
	updated := make([]string, 0, len(botList.Items))
	for _, bi := range botList.Items {
		dutID, err := dutIDFromBotInfo(bi)
		if err != nil {
			return nil, errors.Annotate(err, "failed to insert BotSummary for bot %s", bi.BotId).Err()
		}
		data, err := json.Marshal(fleet.BotSummary{
			DutId: dutID,
		})
		if err != nil {
			return nil, errors.Annotate(err, "failed to insert BotSummary for dut %s", dutID).Err()
		}

		err = datastore.Put(c, &botSummaryEntity{
			DutID: dutID,
			Data:  data,
		})
		if err != nil {
			return nil, errors.Annotate(err, "failed to insert BotSummary for dut %s", dutID).Err()
		}
		updated = append(updated, dutID)
	}
	return updated, nil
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

func summarizeBotsImpl(c context.Context, req *fleet.SummarizeBotsRequest) (*fleet.SummarizeBotsResponse, error) {
	if len(req.Selectors) == 0 {
		return summarizeBotsImplUnfiltered(c)
	}
	return summarizeBotsImplFiltered(c, req.Selectors)
}

func summarizeBotsImplFiltered(c context.Context, sels []*fleet.BotSelector) (*fleet.SummarizeBotsResponse, error) {
	// preallocate to speed up repeated appends.
	// For now, each selector can only yield 0 or 1 BotSummary.
	bss := make([]*fleet.BotSummary, 0, len(sels))

	for _, s := range sels {
		// datastore rejects search for empty key with InvalidKey.
		// For us, this is simply an impossible filter.
		if s.DutId == "" {
			continue
		}

		bse := botSummaryEntity{
			DutID: s.DutId,
		}
		exists, err := datastore.Exists(c, &bse)
		if err != nil {
			return nil, errors.Annotate(err, "failed to summarize bot with dut_id %s", s.DutId).Err()
		}
		if !exists.Any() {
			continue
		}

		if err := datastore.Get(c, &bse); err != nil {
			return nil, errors.Annotate(err, "failed to summarize bot with dut_id %s", s.DutId).Err()
		}
		bs, err := bse.decode(c)
		if err != nil {
			return nil, errors.Annotate(err, "failed to summarize bot with dut_id %s", s.DutId).Err()
		}
		bss = append(bss, bs)
	}
	return &fleet.SummarizeBotsResponse{
		Bots: bss,
	}, nil
}

func summarizeBotsImplUnfiltered(c context.Context) (*fleet.SummarizeBotsResponse, error) {
	var bses []*botSummaryEntity
	q := datastore.NewQuery(botSummaryKind)
	err := datastore.GetAll(c, q, &bses)
	if err != nil {
		return nil, errors.Annotate(err, "failed to summarize bots").Err()
	}

	// preallocate to speed up repeated appends.
	bss := make([]*fleet.BotSummary, 0, len(bses))
	for _, bse := range bses {
		bs, err := bse.decode(c)
		if err != nil {
			return nil, errors.Annotate(err, "failed to summarize bots").Err()
		}
		// Sanity check that returned bots at least have a dut_id.
		if bs.DutId == "" {
			return nil, errors.Annotate(err, "found a bot with no dut_id").Err()
		}
		bss = append(bss, bs)
	}
	return &fleet.SummarizeBotsResponse{
		Bots: bss,
	}, nil
}
