package nlytesyncer

import (
	"context"
	"fmt"
	"infra/unifiedfleet/app/cron"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

const (
	baseURL = "https://nlyte-dev.corp.google.com/nlyte"
)

// Jobs is a list of all the cron jobs that are currently available for running
var Jobs = []*cron.CronTab{
	{
		// Fetch updates from Nlyte
		// Name:     util.CronJobNames["mainBQCronDaily"],
		// Time:     20 * time.Minute,
		TrigType: cron.HOURLY,
		Job:      nlyteSync,
	},
}

// nlyteSync fetch the asset entries of assets modified/updated since last fetch
func nlyteSync(ctx context.Context) error {
	ctx = logging.SetLevel(ctx, logging.Info)
	// The subtracted time should be the same as the frequency for triggering this cron job
	updatedAssets, err := fetchUpdatedAssets(ctx, time.Now().Add(-time.Hour*1))

	if err != nil {
		logging.Errorf(ctx, errors.Annotate(err, "nlyteSync").Err().Error())
		return err
	}

	for assetID := range updatedAssets {
		// Todo: figure out what assettypes of assets have CabinetUNumber
		// Todo: Custom Types: zone(VLAN), row, AssetType(dut, servo, labstation), model, board
		p := &Params{
			Filter: fmt.Sprintf("AssetID EQ %d", assetID),
			Expand: "Asset($select=Tag);LocationGroup($select=LocationGroupID,LocationGroupName;$expand=Parent($select=LocationGroupID,DuplicateLocationGroupName))",
			Select: "AssetID,MaterialType,CabinetAssetID,CabinetUNumber",
		}

		// Todo: make and call the fuction that fetches this asset
		// Todo: Decision engine to decide the type of update
	}

	return nil
}
