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
	"go.chromium.org/luci/common/sync/parallel"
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
	mwAuthenticated := standard.Base().Extend(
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
// this app. Servers should use checkAccess as a Prelude while handling requests to uniformly
// check access across the API.
func checkAccess(c context.Context, _ string, _ proto.Message) (context.Context, error) {
	switch allow, err := auth.IsMember(c, accessGroup); {
	case err != nil:
		return nil, status.Errorf(codes.Internal, "can't check ACL - %s", err)
	case !allow:
		return nil, status.Errorf(codes.PermissionDenied, "permission denied")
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

// swarmingClient creats a SwarmingClient. All trackerServerImpl methods should
// use swarmingClient to obtain a SwarmingClient.
func (tsi *trackerServerImpl) swarmingClient(c context.Context, host string) (SwarmingClient, error) {
	if tsi.swarmingClientHook != nil {
		return tsi.swarmingClientHook(c, host)
	}
	return NewSwarmingClient(c, host)
}

// botSummaryEntity is a datastore entity that stores the fleet.BotSummary in
// JSON format. In effect, this is a cache of task and bot history information
// from the Swarming server over a fixed time period.
type botSummaryEntity struct {
	_kind string `gae:"$kind,fleetBotSummary"`
	// Swarming bot's dut_id dimension. This dimension is an opaque reference
	// to the managed DUT's uuid in skylab inventory data.
	DutID string `gae:"$id"`
	// Data is the fleet.BotSummary object serialized to protobuf binary format.
	Data []byte `gae:",noindex"`
}

// decode deserializes the json serialized BotSummary in botSummaryEntity into
// a new fleet.BotSummary object.
func (bse *botSummaryEntity) decode(c context.Context) (*fleet.BotSummary, error) {
	dest := &fleet.BotSummary{}
	if err := json.NewDecoder(bytes.NewReader(bse.Data)).Decode(dest); err != nil {
		return nil, errors.Annotate(err, "failed to decode botSummaryEntity %s", bse.DutID).Err()
	}
	return dest, nil
}

const (
	botSummaryKind             = "fleetBotSummary"
	dutIDDimensionKey          = "dut_id"
	maxConcurrentSwarmingCalls = 10
)

// RefreshBots implements the fleet.Tracker.RefreshBots() method.
// This function returns a prpc error on failure.
func (tsi *trackerServerImpl) RefreshBots(c context.Context, req *fleet.RefreshBotsRequest) (res *fleet.RefreshBotsResponse, err error) {
	defer func() {
		err = grpcfy(err)
	}()

	sc, err := tsi.swarmingClient(c, swarmingInstance)
	if err != nil {
		return nil, errors.Annotate(err, "failed to obtain Swarming client").Err()
	}

	bots, err := getBotsFromSwarming(c, sc, req.Selectors)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get bots from Swarming").Err()
	}
	updated, err := insertBotSummary(c, bots)
	if err != nil {
		return nil, errors.Annotate(err, "failed to insert bots").Err()
	}
	return &fleet.RefreshBotsResponse{
		DutIds: updated,
	}, nil
}

// SummarizeBots implements the fleet.Tracker.SummarizeBots() method.
// This function returns a prpc error on failure.
func (tsi *trackerServerImpl) SummarizeBots(c context.Context, req *fleet.SummarizeBotsRequest) (res *fleet.SummarizeBotsResponse, err error) {
	defer func() {
		err = grpcfy(err)
	}()

	bses, err := getBotSummariesFromDatastore(c, req.Selectors)
	if err != nil {
		return nil, err
	}
	bss := make([]*fleet.BotSummary, 0, len(bses))
	for _, bse := range bses {
		bs, err := bse.decode(c)
		if err != nil {
			return nil, errors.Annotate(err, "failed to decode bot summary for bot with dut_id %s", bse.DutID).Err()
		}
		bss = append(bss, bs)
	}
	return &fleet.SummarizeBotsResponse{
		Bots: bss,
	}, nil
}

// getBotsFromSwarming lists bots by calling the Swarming service.
func getBotsFromSwarming(c context.Context, sc SwarmingClient, sels []*fleet.BotSelector) ([]*swarming.SwarmingRpcsBotInfo, error) {
	// No filters implies get all bots.
	if len(sels) == 0 {
		bots, err := sc.ListAliveBotsInPool(c, swarmingBotPool, strpair.Map{})
		if err != nil {
			return nil, errors.Annotate(err, "failed to get bots in pool %s", swarmingBotPool).Err()
		}
		return bots, nil
	}

	// Closed by the master goroutine when all bots have been listed.
	botsC := make(chan *swarming.SwarmingRpcsBotInfo, 1)
	errC := make(chan error, 1)
	defer close(errC)
	go func() {
		// This goroutine is referred to as the "master goroutine".
		defer close(botsC)
		sels = dropDuplicateSelectors(sels)
		errC <- parallel.WorkPool(maxConcurrentSwarmingCalls, func(workC chan<- func() error) {
			for i := range sels {
				// In-scope variable for goroutine closure.
				sel := sels[i]
				f := func() error {
					return getFilteredBotsFromSwarming(c, sc, sel, botsC)
				}
				select {
				case <-c.Done():
					return
				case workC <- f:
					continue
				}
			}
		})
	}()

	// For now, each selector can only yield 0 or 1 bot to update.
	bots := make([]*swarming.SwarmingRpcsBotInfo, 0, len(sels))
	for b := range botsC {
		bots = append(bots, b)
	}
	select {
	case err := <-errC:
		return bots, err
	default:
		// WorkPool may terminate silently due to c.Done().
		return bots, c.Err()
	}
}

// getFilteredBotsFromSwarming lists bots for a single selector by calling the Swarming service.
// This function is intended to be used in a parallel.WorkPool().
func getFilteredBotsFromSwarming(c context.Context, sc SwarmingClient, sel *fleet.BotSelector, botsC chan *swarming.SwarmingRpcsBotInfo) error {
	dims := strpair.Map{
		dutIDDimensionKey: []string{sel.DutId},
	}
	bs, err := sc.ListAliveBotsInPool(c, swarmingBotPool, dims)
	if err != nil {
		return errors.Annotate(err, "failed to get bots in pool %s with dimensions %s", swarmingBotPool, dims).Err()
	}
	for _, b := range bs {
		select {
		case <-c.Done():
			// Context error will be returned only once, outside of the WorkPool.
			return nil
		case botsC <- b:
			continue
		}
	}
	return nil
}

// datastore as botSummaryEntity structs.
// insertBotSummary returns the dut_ids of bots inserted.
func insertBotSummary(c context.Context, bots []*swarming.SwarmingRpcsBotInfo) ([]string, error) {
	updated := make([]string, 0, len(bots))
	bss := make([]*botSummaryEntity, 0, len(bots))
	for _, bi := range bots {
		dutID, err := dutIDFromBotInfo(bi)
		if err != nil {
			return nil, errors.Annotate(err, "failed to obtain dutID for bot %s", bi.BotId).Err()
		}
		data, err := json.Marshal(fleet.BotSummary{
			DutId: dutID,
		})
		if err != nil {
			return nil, errors.Annotate(err, "failed to marshal BotSummary for dut %s", dutID).Err()
		}
		bss = append(bss, &botSummaryEntity{
			DutID: dutID,
			Data:  data,
		})
		updated = append(updated, dutID)
	}
	if err := datastore.Put(c, bss); err != nil {
		return nil, errors.Annotate(err, "failed to put BotSummaries").Err()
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

func getBotSummariesFromDatastore(c context.Context, sels []*fleet.BotSelector) ([]*botSummaryEntity, error) {
	// For now, each selector can only yield 0 or 1 BotSummary.
	bses := make([]*botSummaryEntity, 0, len(sels))

	// No selectors implies summarize all bots.
	if len(sels) == 0 {
		q := datastore.NewQuery(botSummaryKind)
		err := datastore.GetAll(c, q, &bses)
		if err != nil {
			return nil, errors.Annotate(err, "failed to get all bots from datastore").Err()
		}
		return bses, nil
	}

	for _, s := range sels {
		// datastore rejects search for empty key with InvalidKey.
		// For us, this is simply an impossible filter.
		if s.DutId == "" {
			continue
		}

		bse := &botSummaryEntity{
			DutID: s.DutId,
		}
		if err := datastore.Get(c, bse); err != nil {
			if datastore.IsErrNoSuchEntity(err) {
				continue
			}
			return nil, errors.Annotate(err, "failed to get bot with dut_id %s from datastore", s.DutId).Err()
		}
		bses = append(bses, bse)
	}
	return bses, nil
}

func dropDuplicateSelectors(sels []*fleet.BotSelector) []*fleet.BotSelector {
	msels := make(map[string]*fleet.BotSelector, len(sels))
	for _, s := range sels {
		msels[s.DutId] = s
	}
	usels := make([]*fleet.BotSelector, 0, len(msels))
	for _, s := range msels {
		usels = append(usels, s)
	}
	return usels
}

func grpcfy(err error) error {
	if err != nil {
		return status.Errorf(codes.Internal, err.Error())
	}
	return nil
}
