// package v2

// import (
// 	"context"
// 	lscommon "infra/labsteak/common"
// 	"infra/libs/skylab/request"
// 	"google.golang.org/grpc"
// 	swarm_v2 "go.chromium.org/luci/swarming/proto/api_v2"
// )

// // Dimensions used to narrow down search for bots
// var dims = []swarm_v2.StringPair{
// 	swarm_v2.StringPair{
// 		Key: "pool",
// 		Value: "ChromeOSSkylab",
// 	},
// }

// func BotCount(ctx context.Context, client *swarm_v2.BotsClient) (int64, error) {
// 	request := swarm_v2.BotsCountRequest{
// 		Dimensions: dims... , 
// 	}

// 	countResponse, err := client.ListBots(ctx, request)
// 		if err != nil {
// 			return nil, err
// 		}

// 	return (countResponse.Count - countResponse.Dead), nil
// }

// func BotList(ctx context.Context, client *swarm_v2.BotsClient) ([]*swarm_v2.BotInfo, error) {
	
// 	// Build initial request arguments
// 	cursor := ""
// 	request := swarm_v2.BotsRequest{
// 		Limit: lscommon.MaxLimit,
// 		Dimensions: dims... ,
// 		IsDead: false,
// 	}
// 	bots := []*swarm_v2.BotInfo
	
// 	// Fetch bots with provided dimensions.
// 	for {
// 		listResponse, err := client.ListBots(ctx, request)
// 		if err != nil {
// 			return nil, err
// 		}

// 		// If there are no elements in the list then break.
// 		if len(botReply.Items) == 0 {
// 			break
// 		}

// 		bots = append(bots, listResponse.items)
		
// 		// No more items to iterate on in the query
// 		if listResponse.Cursor == "" {
// 			break
// 		}

// 		cursocursor = listResponse.Cursor
// 	}

// 	return nil, nil
// }

// func filterDuts() (map[string]lscommon.LabSteakDUT, error) {
// 	return nil, nil
// }

// func GenerateNewLabsteak() (map[string]lscommon.LabSteakDUT, error) {
// 	return nil, nil
// }

// func setUpSwarming() (*swarm_v2.BotsClient, error) {


// 	return nil, nil
// }
