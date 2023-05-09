package v1

import (
	"context"
	"fmt"
	swarm_v1 "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"time"

	"go.chromium.org/luci/auth/client/authcli"
	"google.golang.org/api/option"
	"infra/cmdsupport/cmdlib"
	lscommon "infra/labsteak/common"
)

// botCount pulls checks how many bots we will need to query. [PROBABLY WON'T BE
// USED.]
func BotCount(ctx context.Context, swarmingservice *swarm_v1.Service) (int64, error) {
	botReply, err := swarmingservice.Bots.Count().Dimensions(lscommon.Dims...).Do()
	if err != nil {
		return -1, err
	}

	fmt.Println(botReply.Count)

	return botReply.Count, nil
}

// Query all the bots in swarming which match our provided dimensions.
func BotList(ctx context.Context, swarmingservice *swarm_v1.Service, count int64) ([]*swarm_v1.SwarmingRpcsBotInfo, error) {
	// Will store all botItems received from swarming.
	bots := []*swarm_v1.SwarmingRpcsBotInfo{}

	// If the query has more results than maxLimit a cursor will be provided to
	// continue iterating on the query results in subsequent pRPC calls.
	cursor := ""
	for {
		// Query swarming for bots with the provided dimensions via pRPC.
		botReply, err := swarmingservice.Bots.List().Context(ctx).Dimensions(lscommon.Dims...).IsDead("FALSE").Cursor(cursor).Limit(lscommon.MaxLimit).Do()
		if err != nil {
			return nil, err
		}

		// If there are no elements in the list then break.
		if len(botReply.Items) == 0 {
			break
		}

		// Add received bots to the list for tracking.
		bots = append(bots, botReply.Items...)

		
		// Query is <= maxLimit so a cursor wasn't needed.
		if botReply.Cursor == "" {
			break
		}
		
		// Update the cursor.
		cursor = botReply.Cursor
	}

	return bots, nil
}

// filterDuts filters out the duts from GCE bots sent to us from swarming. It
// checks for presence of dut_name to determine if it is a DUT.
func filterDuts(ctx context.Context, botList []*swarm_v1.SwarmingRpcsBotInfo) (map[string]lscommon.LabSteakDUT, error) {
	// Make the tracking map.
	duts := make(map[string]lscommon.LabSteakDUT)

	// Filter Out Duts
	for _, bot := range botList {
		// Turn dimensions into a map for easier processing.
		dimMap := make(map[string][]string)
		for _, dim := range bot.Dimensions {
			dimMap[dim.Key] = dim.Value
		}

		// Check if bot is a DUT not GCE
		if val, ok := dimMap["dut_name"]; ok {
			dut := lscommon.LabSteakDUT{
				DutName: val[0],
			}
			if val, ok := dimMap["dut_id"]; ok {
				dut.DutId = val[0]
			}
			if val, ok := dimMap["label-board"]; ok {
				dut.Board = val[0]
			}
			if val, ok := dimMap["label-model"]; ok {
				dut.Model = val[0]
			}
			if val, ok := dimMap["dut_state"]; ok {
				dut.State = val[0]
			}

			// dut.Dimensions = bot.Dimensions
			dut.FirstSeenTs = bot.FirstSeenTs

			// Swarming omits the z for timezone. This defaults it to UTC like it is
			// stored in swarming.
			dut.LastSeenTs = bot.LastSeenTs + "Z"

			// Swarming stores history of dead bots so in some cases the bot died then
			// came back. This checks to make sure we don't overwrite an active bot
			// with a dead bot.
			if prevDUT, ok := duts[dut.DutName]; ok {
				prevTime, err := time.Parse(time.RFC3339, prevDUT.LastSeenTs)
				if err != nil {
					return nil, err
				}
				nowTime, err := time.Parse(time.RFC3339, dut.LastSeenTs)
				if err != nil {
					return nil, err
				}
				if nowTime.After(prevTime) {
					duts[dut.DutName] = dut
				}
			} else {
				duts[dut.DutName] = dut
			}
		}
	}

	return duts, nil
}

func GenerateNewLabsteak(ctx context.Context, authFlags *authcli.Flags) (map[string]lscommon.LabSteakDUT, error) {
	swarmingService, err := setUpSwarming(ctx, authFlags)
	if err != nil {
		return nil, err
	}

	// Find Count of maximum bots in swarming
	botCount, err := BotCount(ctx, swarmingService)
	if err != nil {
		return nil, err
	}

	fmt.Printf("Total swarming bots: %d\n", botCount)

	// Get list of bots
	botList, err := BotList(ctx, swarmingService, botCount)
	if err != nil {
		return nil, err
	}

	// Filter out Duts
	dutList, err := filterDuts(ctx, botList)
	if err != nil {
		return nil, err
	}

	fmt.Printf("Total DUTs: %d\n", len(dutList))

	// Write to file
	err = lscommon.WriteToFile(dutList, "./generated/v1LS.json")
	if err != nil {
		return nil, err
	}

	return dutList, err
}

func setUpSwarming(ctx context.Context, authFlags *authcli.Flags) (*swarm_v1.Service, error) {
	httpClient, err := cmdlib.NewHTTPClient(ctx, authFlags)
	if err != nil {
		return nil, err
	}
	swarmingservice, err := swarm_v1.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, err
	}
	swarmingservice.BasePath = "https://chromeos-swarming.appspot.com/_ah/api/swarming/v1/"

	return swarmingservice, nil
}
