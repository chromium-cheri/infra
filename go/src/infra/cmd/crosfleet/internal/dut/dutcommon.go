// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"
	"fmt"
	"strings"

	"infra/cmd/crosfleet/internal/common"
	"infra/cmd/crosfleet/internal/site"
	"infra/cmdsupport/cmdlib"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
	ufsutil "infra/unifiedfleet/app/util"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	swarmingapi "go.chromium.org/luci/swarming/proto/api_v2"
	"google.golang.org/grpc/metadata"
)

const schedukePoolsURL = "https://chrome-internal.googlesource.com/chromeos/infra/config/+/refs/heads/main/testingconfig/ctp2_pools.txt?format=text"

// newSwarmingBotClient returns a new bot client service to interact with.
func newSwarmingBotsClient(ctx context.Context, swarmingHost string, authFlags *authcli.Flags) (swarmingapi.BotsClient, error) {
	httpClient, err := cmdlib.NewHTTPClient(ctx, authFlags)
	if err != nil {
		return nil, err
	}
	return swarmingapi.NewBotsClient(&prpc.Client{
		C:       httpClient,
		Options: site.DefaultPRPCOptions,
		Host:    swarmingHost,
	},
	), nil
}

// hostnameToBotID returns the bot ID for a given DUT hostname.
func hostnameToBotID(ctx context.Context, swarmingBotsClient swarmingapi.BotsClient, hostname string) (string, error) {
	botsListReply, err := swarmingBotsClient.ListBots(ctx, &swarmingapi.BotsRequest{
		Limit: 1,
		Dimensions: []*swarmingapi.StringPair{
			{
				Key:   "dut_name",
				Value: hostname,
			},
		},
	})
	if err != nil {
		return "", err
	}
	bots := botsListReply.GetItems()
	if len(bots) == 0 {
		return "", errors.Reason(fmt.Sprintf("Invalid host %s: no associated Swarming bots found", hostname)).Err()
	}
	return bots[0].BotId, nil
}

// countBotsWithDims returns the number of Swarming bots satisfying the given
// Swarming dimensions.
func countBotsWithDims(ctx context.Context, s swarmingapi.BotsClient, dimsMap map[string]string) (*swarmingapi.BotsCount, error) {
	var dims []*swarmingapi.StringPair
	for key, val := range dimsMap {
		dims = append(dims, &swarmingapi.StringPair{Key: key, Value: val})
	}
	return s.CountBots(ctx, &swarmingapi.BotsCountRequest{
		Dimensions: dims,
	})
}

// contextWithOSNamespace adds an "os" namespace to the given context, which
// is required for API calls to UFS.
func contextWithOSNamespace(ctx context.Context) context.Context {
	osMetadata := metadata.Pairs(ufsutil.Namespace, ufsutil.OSNamespace)
	return metadata.NewOutgoingContext(ctx, osMetadata)
}

// schedukePools retrieves the Swarming pools that Scheduke currently schedules.
func schedukePools() ([]string, error) {
	fileText, err := common.FetchFileFromURL(schedukePoolsURL)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(fileText), ","), nil
}

// NewVanillaUFSClient returns a plain, non-interfaced UFS client (as opposed to
// the client returned from the crosfleet/internal/ufs package, which is
// implemented as an interface to play nicely with unit tests).
func NewVanillaUFSClient(ctx context.Context, ufsService string, authFlags *authcli.Flags) (ufsapi.FleetClient, error) {
	httpClient, err := cmdlib.NewHTTPClient(ctx, authFlags)
	if err != nil {
		return nil, err
	}
	return ufsapi.NewFleetPRPCClient(&prpc.Client{
		C:       httpClient,
		Host:    ufsService,
		Options: site.DefaultPRPCOptions,
	}), nil
}
