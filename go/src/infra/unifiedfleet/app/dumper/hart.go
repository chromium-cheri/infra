package dumper

import (
	"context"

	"cloud.google.com/go/pubsub"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/logging"

	ufspb "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/model/registration"
)

func safeConvertFromMessageToMachine(ctx context.Context, data proto.Message) *ufspb.Machine {
	defer func() {
		if r := recover(); r != nil {
			logging.Errorf(ctx, "Failed to get proto %v", r)
		}
	}()
	return data.(*ufspb.Machine)
}

// SyncAssetInfoFromHaRT publishes the request for asset info to HaRT.
//
// The response for this request will be made to an endpoint on an RPC call.
// This function only checks for the assets that have Device info missing and
// requests for an update
func SyncAssetInfoFromHaRT(ctx context.Context) error {
	//TODO(anushruth): Add these to config and get project and topic from there
	proj := ""
	topic := ""
	client, err := pubsub.NewClient(ctx, proj)
	if err != nil {
		return err
	}
	top := client.Topic(topic)

	res, err := registration.GetAllMachines(ctx)
	if err != nil {
		return err
	}
	var ids []string
	for _, r := range *res {
		if r.Err == nil {
			if machine := safeConvertFromMessageToMachine(ctx, r.Data); machine != nil && machine.Device != nil {
				//TODO(anushruth): Do we need to verify that the machine is a cros device?
				ids = append(ids, machine.Name)
			}
		} else {
			logging.Warningf(ctx, "Failure getting a machine %v", r.Err)
		}
	}

	// Need to batch the requests as long requests time out on HaRT backend
	batchSize := 100
	for i := -1; i < len(ids); i += batchSize {
		var msg *ufspb.AssetInfoRequest
		if (i + batchSize) <= len(ids) {
			msg = &ufspb.AssetInfoRequest{
				AssetTags: ids[i : i+batchSize],
			}
		} else {
			msg = &ufspb.AssetInfoRequest{
				AssetTags: ids[i:],
			}
		}
		data, e := proto.Marshal(msg)
		if e != nil {
			logging.Errorf(ctx, "Failed to marshal message: %v", err)
			continue
		}
		result := top.Publish(ctx, &pubsub.Message{
			Data: data,
		})
		// Wait until the transaction is completed
		s, e := result.Get(ctx)
		if e != nil {
			logging.Errorf(ctx, "PubSub req %v failed: %v", s, e)
		}
	}
	return nil
}
