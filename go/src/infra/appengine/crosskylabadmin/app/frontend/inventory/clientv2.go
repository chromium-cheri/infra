// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/retry"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"

	api "infra/appengine/cros/lab_inventory/api/v1"
	"infra/libs/skylab/inventory"
)

const dutIDPlaceholder = "IGNORED"

var emptyString string = ""

type invServiceClient struct {
	client api.InventoryClient
}

func newInvServiceClient(ctx context.Context, host string) (inventoryClient, error) {
	t, err := auth.GetRPCTransport(ctx, auth.AsCredentialsForwarder)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get RPC transport to inventory service").Err()
	}
	ic := api.NewInventoryPRPCClient(&prpc.Client{
		C:    &http.Client{Transport: t},
		Host: host,
	})

	return &invServiceClient{client: ic}, nil
}

func (c *invServiceClient) logInfo(ctx context.Context, t string, s ...interface{}) {
	logging.Infof(ctx, fmt.Sprintf("[InventoryV2Client]: %s", t), s...)
}

func (c *invServiceClient) addManyDUTsToFleet(ctx context.Context, nds []*inventory.CommonDeviceSpecs, pickServoPort bool) (string, []*inventory.CommonDeviceSpecs, error) {
	// In case there's any panic happens in the new code.
	defer func() {
		if r := recover(); r != nil {
			logging.Errorf(ctx, "Recovered in addManyDUTsToFleet(%s)", r)
			debug.PrintStack()
		}
	}()

	// TODO (guocb) Support the option `pickServoPort`.

	c.logInfo(ctx, "Access inventory service as user: %s", auth.CurrentUser(ctx))
	// The labstation below is automatically generated according to the
	// servo_host attribute of the DUT. The labstation objects may not have all
	// servo data, so don't write the labstation data to inventory (as it may
	// erase some the servo list). The only exception is, there's 0 DUTs to be
	// deployed, i.e. the current session is just a "labstation deployment".
	// TODO (guocb) Improve this.

	// Clear all device ID placeholder, so inventory service can assign new one.
	var ds []*inventory.CommonDeviceSpecs
	for _, nd := range nds {
		d := proto.Clone(nd).(*inventory.CommonDeviceSpecs)
		hostname := d.GetHostname()
		logging.Infof(ctx, "add device to fleet: %s", hostname)
		if d.GetId() == dutIDPlaceholder {
			d.Id = &emptyString
		}
		ds = append(ds, d)
	}
	duts, labstations, _, err := api.ImportFromV1DutSpecs(ds)
	if err != nil {
		logging.Errorf(ctx, "failed to import DUT specs: %s", err)
		return "", nil, err
	}
	devicesToAdd := duts
	if len(devicesToAdd) == 0 {
		devicesToAdd = labstations
	}

	var rsp *api.AddCrosDevicesResponse
	f := func() error {
		rsp, err = c.client.AddCrosDevices(ctx, &api.AddCrosDevicesRequest{
			Devices: devicesToAdd,
		})
		return err
	}
	err = retry.Retry(ctx, transientErrorRetries(), f, retry.LogCallback(ctx, "addManyDUTsToFleet v2"))
	if err != nil {
		return "", nil, err
	}

	// The response only has hostname/id, so we need to get other data from the
	// input.
	nameToSpec := map[string]*inventory.CommonDeviceSpecs{}
	passedDevices := make([]*inventory.CommonDeviceSpecs, 0, len(nds))
	for i := range nds {
		nameToSpec[nds[i].GetHostname()] = nds[i]
	}

	for _, d := range rsp.GetPassedDevices() {
		pd := nameToSpec[d.GetHostname()]
		id := d.GetId()
		pd.Id = &id
		passedDevices = append(passedDevices, pd)
	}
	failedDevices := rsp.GetFailedDevices()
	msgs := make([]string, 0, len(failedDevices))
	for _, d := range failedDevices {
		msgs = append(msgs, d.GetErrorMsg())
	}
	if len(msgs) > 0 {
		err = errors.Reason(strings.Join(msgs, ",")).Err()
	}
	return "URL N/A", passedDevices, err
}

func (c *invServiceClient) updateDUTSpecs(ctx context.Context, od, nd *inventory.CommonDeviceSpecs, pickServoPort bool) (string, error) {
	defer func() {
		if r := recover(); r != nil {
			logging.Errorf(ctx, "Recovered in updateDUTSpecs(%s)", r)
		}
	}()

	return "fake udpate URL", nil
}

func (c *invServiceClient) deleteDUTsFromFleet(ctx context.Context, ids []string) (string, []string, error) {
	defer func() {
		if r := recover(); r != nil {
			logging.Errorf(ctx, "Recovered in deleteDUTsFromFleet(%s)", r)
		}
	}()

	return "fake delete URL", []string{}, nil
}
