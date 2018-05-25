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
	"net/http"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes/empty"
	"go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware/standard"
	"go.chromium.org/luci/common/data/rand/mathrand"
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

func (tsi *trackerServerImpl) RefreshBots(c context.Context, _ *fleet.RefreshBotsRequest) (*empty.Empty, error) {
	return &empty.Empty{}, nil
}

func (tsi *trackerServerImpl) SummarizeBots(c context.Context, _ *fleet.SummarizeBotsRequest) (*fleet.SummarizeBotsResponse, error) {
	client, err := tsi.swarmingClient(c, swarmingInstance)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	botList, err := client.ListAliveBotsInPool(swarmingBotPool)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	response := &fleet.SummarizeBotsResponse{
		Bots: []*fleet.BotSummary{},
	}
	for _, item := range botList.Items {
		response.Bots = append(response.Bots, &fleet.BotSummary{
			BotId: item.BotId,
		})
	}
	return response, nil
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
