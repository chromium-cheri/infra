// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jobs

import (
	"context"
	"sync"
	"time"

	"google.golang.org/grpc/metadata"

	"go.chromium.org/luci/common/logging"

	"infra/cros/dutstate"
	"infra/device_manager/internal/controller"
	"infra/device_manager/internal/external"
	"infra/device_manager/internal/frontend"
	"infra/device_manager/internal/model"
	"infra/libs/fleet/device"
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
func ImportUFSDevices(ctx context.Context, serviceClients frontend.ServiceClients) error {
	// TODO (b/331644796): Import non-OS device data
	// TODO (b/328662436): Collect metrics
	ctx = setupContext(ctx, ufsUtil.OSNamespace)
	ufsClient, err := external.NewUFSClient(ctx, "ufs.api.cr.dev")
	if err != nil {
		return err
	}
	serviceClients.UFSClient = ufsClient
	res, err := serviceClients.UFSClient.ListMachineLSEs(ctx, &ufsAPI.ListMachineLSEsRequest{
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
			go upsertDeviceData(ctx, &wg, serviceClients, l)
		}
		wg.Wait()
		res, err = serviceClients.UFSClient.ListMachineLSEs(ctx, &ufsAPI.ListMachineLSEsRequest{
			PageSize:  1000,
			PageToken: res.GetNextPageToken(),
			KeysOnly:  true,
		})
	}

	return nil
}

func upsertDeviceData(ctx context.Context, wg *sync.WaitGroup, serviceClients frontend.ServiceClients, lse *ufspb.MachineLSE) {
	// catch panic and continue
	defer func() {
		if err := recover(); err != nil {
			logging.Debugf(ctx, "panic occurred: %s", err)
		}
		wg.Done()
	}()
	deviceData, err := serviceClients.UFSClient.GetDeviceData(ctx, &ufsAPI.GetDeviceDataRequest{
		Hostname: lse.GetName(),
	})
	if err != nil {
		logging.Warningf(ctx, "ImportUFSDevices: %s", err)
	}
	r := func(e error) { logging.Debugf(ctx, "sanitize dimensions: %s\n", e) }

	// process Device, upsert to db, and publish DeviceEvent
	var deviceModel model.Device
	if deviceData.GetResourceType() == ufsAPI.GetDeviceDataResponse_RESOURCE_TYPE_CHROMEOS_DEVICE {
		ds := dutstate.Read(ctx, serviceClients.UFSClient, deviceData.GetChromeOsDeviceData().GetLabConfig().GetName())
		dims := device.GetDUTBotDims(ctx, r, ds, deviceData.GetChromeOsDeviceData())
		schedLabels := make(model.SchedulableLabels)
		for k, v := range dims {
			schedLabels[k] = model.LabelValues{
				Values: v,
			}
		}
		deviceModel = model.Device{
			ID:                deviceData.GetChromeOsDeviceData().GetLabConfig().GetHostname(),
			DeviceType:        "DEVICE_TYPE_PHYSICAL",
			SchedulableLabels: schedLabels,
			LastUpdatedTime:   time.Now(),
			IsActive:          true,
		}

		// Upsert deviceModel to DM db
		tx, err := serviceClients.DBClient.Conn.BeginTx(ctx, nil)
		if err != nil {
			return
		}

		err = model.UpsertDevice(ctx, tx, deviceModel)
		if err != nil {
			return
		}

		if err = tx.Commit(); err != nil {
			return
		}

		err = controller.PublishDeviceEvent(ctx, serviceClients.PubSubClient, deviceModel)
		if err != nil {
			return
		}
	}
}
