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
	"fmt"
	"net/http"
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes/empty"
	"go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware/standard"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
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

// TODO(pprabhu): use luci-config for these configuration options.
const (
	// luci-auth group controlling access to admin app APIs.
	accessGroup = "chromeos-skylab-bot-fleet-access"
	// Swarming instance hosting skylab bots.
	swarmingInstance = "chrome-swarming.appspot.com"
	// Swarming bot pool containing skylab bots.
	swarmingBotPool = "ChromeOSSkylab"
)

func getSwarmingClient(c context.Context, host string) (*swarming.Service, error) {
	c, _ = context.WithTimeout(c, 60*time.Second)
	t, err := auth.GetRPCTransport(c, auth.AsSelf)
	if err != nil {
		return nil, err
	}
	sc, err := swarming.New(&http.Client{Transport: t})
	if err != nil {
		return nil, err
	}
	sc.BasePath = fmt.Sprintf("https://%s/_ah/api/swarming/v1/", host)
	return sc, nil
}

type botsServerImpl struct{}

func (s *botsServerImpl) List(c context.Context, e *empty.Empty) (*fleet.ListBotsResponse, error) {
	client, err := getSwarmingClient(c, swarmingInstance)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to create swarming client for host %s: %s", swarmingInstance, err)
	}
	call := client.Bots.List().Dimensions(fmt.Sprintf("pool:%s", swarmingBotPool))
	botList, err := call.Context(c).Do()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to call Swarming::Bots.List: %s", err)
	}

	response := &fleet.ListBotsResponse{
		Bots: []*fleet.GetBotResponse{},
	}
	for _, item := range botList.Items {
		response.Bots = append(response.Bots, &fleet.GetBotResponse{
			BotId: item.BotId,
		})
	}
	return response, nil
}

func (s *botsServerImpl) Get(c context.Context, req *fleet.GetBotRequest) (*fleet.GetBotResponse, error) {

	return &fleet.GetBotResponse{}, nil
}

func NewBotsServer() fleet.BotsServer {
	return &botsServerImpl{}
}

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
	fleet.RegisterBotsServer(&api, &fleet.DecoratedBots{
		Service: NewBotsServer(),
		Prelude: checkAccess,
	})

	discovery.Enable(&api)
	api.InstallHandlers(r, mwAuthenticated)
	http.DefaultServeMux.Handle("/", r)
}
