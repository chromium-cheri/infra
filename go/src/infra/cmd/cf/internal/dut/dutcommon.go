package dut

import (
	"context"

	"infra/cmd/shivas/site"
	"infra/cmdsupport/cmdlib"
	ufsutil "infra/unifiedfleet/app/util"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/grpc/metadata"

	swarmingapi "go.chromium.org/luci/swarming/proto/api_v2"
)

// contextWithOSNamespace adds an "os" namespace to the given context, which
// is required for API calls to UFS.
func contextWithOSNamespace(ctx context.Context) context.Context {
	osMetadata := metadata.Pairs(ufsutil.Namespace, ufsutil.OSNamespace)
	return metadata.NewOutgoingContext(ctx, osMetadata)
}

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
