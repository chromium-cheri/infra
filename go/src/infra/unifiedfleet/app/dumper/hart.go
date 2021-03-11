package dumper

import (
	"context"
	"strings"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/google/uuid"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/unifiedfleet/app/config"
	"infra/unifiedfleet/app/model/registration"
	"infra/unifiedfleet/app/util"
)

// SyncAssetInfoFromHaRT publishes the request for asset info to HaRT.
//
// The response for this request will be made to an endpoint on an RPC call.
// This function only checks for the assets that have Device info missing or
// the last update on the device was 48 hours ago.
func SyncAssetInfoFromHaRT(ctx context.Context) error {
	// In UFS write to 'os' namespace
	var err error
	ctx, err = util.SetupDatastoreNamespace(ctx, util.OSNamespace)
	if err != nil {
		return err
	}

	// Create a pubsub topic for publishing
	conf := config.Get(ctx).GetHart()
	proj := conf.GetProject()
	topic := conf.GetTopic()
	client, err := pubsub.NewClient(ctx, proj)
	if err != nil {
		return errors.Annotate(err, "Unable to create pubsub client for %s", proj).Err()
	}
	top := client.Topic(topic)
	// Topic's publish methods creates a few go routines. Call stop before returning.
	defer top.Stop()
	// Close client before returning
	defer client.Close()

	res, err := registration.GetAllAssets(ctx)
	if err != nil {
		logging.Errorf(ctx, "Unable to get assets %v", err)
		return err
	}
	ids := make([]string, 0, len(res))
	for _, r := range res {
		// Request an update, if we don't have asset info or the last update
		// was more than 2 days ago. Filter out uuids, any name with " character in them and macs
		// Filtering out " because of how HaRT does their queries.
		if _, err := uuid.Parse(r.Name); err != nil && !strings.Contains(r.Name, `"`) && !macRegex.MatchString(r.Name) && (r.Info == nil || time.Since(r.UpdateTime.AsTime()).Hours() > 48.00) {
			ids = append(ids, r.Name)
		}
	}
	logging.Infof(ctx, "Updating %v devices", len(ids))
	// Need to batch the requests as long requests time out on HaRT backend
	// TODO(anushruth): Get batchSize from config
	batchSize := 100
	for i := 0; i < len(ids); i += batchSize {
		var req []string
		if (i + batchSize) <= len(ids) {
			req = ids[i : i+batchSize]
		} else {
			req = ids[i:]
		}
		err := util.PublishHaRTAssetInfoRequest(ctx, top, req)
		if err != nil {
			logging.Warningf(ctx, "Failed to publish asset info request to %s: %v", proj, err)
		}
	}
	return nil
}
