// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jobs

import (
	"context"
	"fmt"
	"sync"

	"cloud.google.com/go/pubsub"
	"google.golang.org/grpc/metadata"

	"go.chromium.org/luci/common/logging"

	"infra/cros/dutstate"
	"infra/device_manager/internal/controller"
	"infra/device_manager/internal/database"
	"infra/device_manager/internal/external"
	"infra/device_manager/internal/model"
	"infra/libs/skylab/inventory/swarming"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// setupContext sets up context with a UFS namespace.
func setupContext(ctx context.Context, namespace string) context.Context {
	md := metadata.Pairs(ufsUtil.Namespace, namespace)
	return metadata.NewOutgoingContext(ctx, md)
}

// ImportUFSDevices registers the cron to trigger import for all Device
// information from UFS.
func ImportUFSDevices(ctx context.Context, dbClient database.Client, psClient *pubsub.Client) error {
	// TODO (b/331644796): Import non-OS device data
	// TODO (b/328662436): Collect metrics
	ctx = setupContext(ctx, "os")
	client, err := external.NewUFSClient(ctx, "ufs.api.cr.dev")
	if err != nil {
		return err
	}
	res, err := client.ListMachineLSEs(ctx, &ufsAPI.ListMachineLSEsRequest{
		PageSize: 1000,
		KeysOnly: true,
	})
	for res.GetNextPageToken() != "" {
		if err != nil {
			return err
		}

		// Loop through all MachineLSEs and save as Devices
		wg := sync.WaitGroup{}
		for _, l := range res.GetMachineLSEs() {
			wg.Add(1)
			go func(lse *ufspb.MachineLSE) {
				// catch panic and continue
				defer func() {
					if err := recover(); err != nil {
						logging.Debugf(ctx, "panic occurred: %s", err)
					}
					wg.Done()
				}()
				deviceData, err := client.GetDeviceData(ctx, &ufsAPI.GetDeviceDataRequest{
					Hostname: lse.GetName(),
				})
				if err != nil {
					logging.Warningf(ctx, "ImportUFSDevices: %s", err)
				}
				r := func(e error) { logging.Infof(ctx, "sanitize dimensions: %s\n", err) }

				// process Device, upsert to db, and publish DeviceEvent
				var device model.Device
				if deviceData.GetResourceType() == ufsAPI.GetDeviceDataResponse_RESOURCE_TYPE_CHROMEOS_DEVICE {
					dims := getBotDimensions(ctx, client, r, deviceData.GetChromeOsDeviceData())
					schedLabels := make(model.SchedulableLabels)
					for k, v := range dims {
						schedLabels[k] = model.LabelValues{
							Values: v,
						}
					}
					device = model.Device{
						ID:                deviceData.GetChromeOsDeviceData().GetLabConfig().GetHostname(),
						DeviceType:        "DEVICE_TYPE_PHYSICAL",
						SchedulableLabels: schedLabels,
					}

					// Upsert device to DM db
					tx, err := dbClient.Conn.BeginTx(ctx, nil)
					if err != nil {
						return
					}

					err = model.UpsertDevice(ctx, tx, device)
					if err != nil {
						return
					}

					if err = tx.Commit(); err != nil {
						return
					}

					err = controller.PublishDeviceEvent(ctx, psClient, device)
					if err != nil {
						return
					}
				}
			}(l)
		}
		wg.Wait()
		res, err = client.ListMachineLSEs(ctx, &ufsAPI.ListMachineLSEsRequest{
			PageSize:  1000,
			PageToken: res.GetNextPageToken(),
			KeysOnly:  true,
		})
	}

	return nil
}

// getBotDimensions gets all Swarming dimensions of a bot.
func getBotDimensions(ctx context.Context, client ufsAPI.FleetClient, r swarming.ReportFunc, deviceData *ufspb.ChromeOSDeviceData) swarming.Dimensions {
	ds := dutstate.Read(ctx, client, deviceData.GetLabConfig().GetName())

	c := deviceData.GetDutV1().GetCommon()
	dims := swarming.Convert(c.GetLabels())
	dims["dut_id"] = []string{c.GetId()}
	dims["dut_name"] = []string{c.GetHostname()}
	if v := c.GetHwid(); v != "" {
		dims["hwid"] = []string{v}
	}
	if v := c.GetSerialNumber(); v != "" {
		dims["serial_number"] = []string{v}
	}
	if v := c.GetLocation(); v != nil {
		location := fmt.Sprintf("%s-row%d-rack%d-host%d",
			v.GetLab().GetName(), v.GetRow(), v.GetRack(), v.GetHost())
		dims["location"] = []string{location}
	}
	dims["dut_state"] = []string{string(ds.State)}
	dims["ufs_zone"] = []string{deviceData.GetLabConfig().GetZone()}

	// Only expose the label when there is a valid value for logical zone.
	if deviceData.GetLabConfig().GetLogicalZone() != ufspb.LogicalZone_LOGICAL_ZONE_UNSPECIFIED {
		dims["logical_zone"] = []string{deviceData.GetLabConfig().GetLogicalZone().String()}
	}
	swarming.Sanitize(dims, r)
	return dims
}
