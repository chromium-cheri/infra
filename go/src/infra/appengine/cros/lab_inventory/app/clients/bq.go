// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package clients interacts with different external clients.
package clients

import (
	"fmt"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/bq"
	"golang.org/x/net/context"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/chromiumos/infra/proto/go/lab"
	bqapi "infra/appengine/cros/lab_inventory/api/bigquery"
	invBq "infra/appengine/cros/lab_inventory/app/bq"
	invDs "infra/libs/cros/lab_inventory/datastore"
)

// UploadLabConfigToBq upload lab configs to bigquery
func UploadLabConfigToBq(ctx context.Context, hostnames []string) error {
	rows := make([]proto.Message, 0, len(hostnames))
	for _, h := range hostnames {
		e, err := invDs.GetDevicesByHostname(ctx, h)
		if datastore.IsErrNoSuchEntity(err) {
			rows = append(rows, getDeleted(h))
			continue
		}
		if err == invDs.ErrDuplicatedEntity {
			rows = append(rows, getDuplicated(h))
			continue
		}
		if err != nil {
			logging.Warningf(ctx, "skip inserting host %s: %s", h, err)
			continue
		}
		newRow, err := getLabConfigRow(e)
		if err != nil {
			logging.Warningf(ctx, "fail to get bq row for %s: %s", h, err)
		}
		rows = append(rows, newRow)
	}

	client := invBq.Get(ctx)
	if client == nil {
		logging.Warningf(ctx, "fail to initialize context? bigquery client is missing")
		return errors.New("context doesn't contain the bigquery client")
	}
	up := bq.NewUploader(ctx, client, "", "lab")
	return up.Put(ctx, rows...)
}

func getDeleted(h string) *bqapi.LabInventory {
	return &bqapi.LabInventory{
		Hostname: h,
		Removed:  true,
	}
}

func getDuplicated(h string) *bqapi.LabInventory {
	return &bqapi.LabInventory{
		Hostname:   h,
		Duplicated: true,
	}
}

func getLabConfigRow(e *invDs.DeviceEntity) (*bqapi.LabInventory, error) {
	var d lab.ChromeOSDevice
	if err := proto.Unmarshal(e.LabConfig, &d); err != nil {
		return nil, errors.Annotate(err, fmt.Sprintf("fail to unmarshal lab.ChromeOSDevice for device %s, %s", e.ID, e.Hostname)).Err()
	}
	t, err := ptypes.TimestampProto(e.Updated)
	if err != nil {
		return nil, err
	}
	return &bqapi.LabInventory{
		Id:          string(e.ID),
		Hostname:    e.Hostname,
		Device:      &d,
		UpdatedTime: t,
		Removed:     false,
		Duplicated:  false,
	}, nil
}
