package app

import (
	"reflect"
	"testing"

	"go.chromium.org/luci/appengine/gaetesting"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/data/strpair"
	"golang.org/x/net/context"

	"infra/appengine/crosskylabadmin/api/fleet/v1"
)

// fakeSwarmingClient implements SwarmingClient.
type fakeSwarmingClient struct {
	t *testing.T

	// pool is the single common pool that all bots belong to.
	pool string

	// botInfo maps the dut_id for a bot to its BotInfo.
	botInfos map[string]*swarming.SwarmingRpcsBotInfo
}

func (fsc *fakeSwarmingClient) ListAliveBotsInPool(pool string, dims strpair.Map) (*swarming.SwarmingRpcsBotList, error) {
	resp := &swarming.SwarmingRpcsBotList{}
	if pool != fsc.pool {
		return resp, nil
	}
	// Keep the fake implementation simple.
	switch len(dims) {
	case 0:
		for _, bi := range fsc.botInfos {
			resp.Items = append(resp.Items, bi)
		}
	case 1:
		k := dims.Get("dut_id")
		if k == "" {
			fsc.t.Fatalf("got dims %s, want a single key: dut_id", dims)
		}
		bi, ok := fsc.botInfos[k]
		if ok {
			resp.Items = append(resp.Items, bi)
		}
	}
	return resp, nil
}

func TestList(t *testing.T) {
	t.Parallel()

	c := gaetesting.TestingContextWithAppID("dev~infra-crosskylabadmin")
	fsc := fakeSwarmingClient{
		t:    t,
		pool: swarmingBotPool,
		botInfos: map[string]*swarming.SwarmingRpcsBotInfo{
			"dut_1": &swarming.SwarmingRpcsBotInfo{
				Dimensions: []*swarming.SwarmingRpcsStringListPair{
					{
						Key:   "dut_id",
						Value: []string{"dut_1"},
					},
				},
			},
		},
	}

	server := trackerServerImpl{
		swarmingClientHook: func(context.Context, string) (SwarmingClient, error) {
			return &fsc, nil
		},
	}

	bs := []*fleet.BotSelector{
		&fleet.BotSelector{
			DutId: "dut_1",
		},
	}
	resp, err := server.RefreshBots(c, &fleet.RefreshBotsRequest{
		Selectors: bs,
	})
	if err != nil {
		t.Errorf("Error when refreshing dut dut_1: %s", err)
	}
	expected := &fleet.RefreshBotsResponse{
		DutIds: []string{"dut_1"},
	}
	if !reflect.DeepEqual(resp, expected) {
		t.Errorf("Incorrect RefreshBots response, got %#v, want %#v", resp, expected)
	}
}
