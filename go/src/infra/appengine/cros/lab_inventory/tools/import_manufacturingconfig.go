// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/bq"
	"infra/libs/skylab/inventory"

	"go.chromium.org/chromiumos/infra/proto/go/manufacturing"
	apibq "infra/appengine/cros/lab_inventory/api/bigquery"
)

func dumpMC(duts []*inventory.DeviceUnderTest) error {
	ctx := context.Background()
	mcs := make([]*manufacturing.Config, 0)
	for _, d := range duts {
		hwid := getHWID(d.GetCommon().GetAttributes())
		if hwid == "" {
			continue
		}
		c := manufacturing.Config{
			ManufacturingId: &manufacturing.ConfigID{
				Value: hwid,
			},
			DevicePhase: getPhase(d.GetCommon().GetLabels().GetPhase()),
			Cr50Phase:   getCr50Phase(d.GetCommon().GetLabels().GetCr50Phase()),
			Cr50KeyEnv:  getCr50KeyEnv(d.GetCommon().GetLabels().GetCr50RoKeyid()),
		}
		mcs = append(mcs, &c)
	}
	if err := uploadMCToBq(ctx, mcs); err != nil {
		log.Fatalf("upload error %s", err)
	}
	return nil
}

func getHWID(attrs []*inventory.KeyValue) string {
	for _, att := range attrs {
		if att.GetKey() == "HWID" {
			return att.GetValue()
		}
	}
	return ""
}

func getPhase(p inventory.SchedulableLabels_Phase) manufacturing.Config_Phase {
	return manufacturing.Config_Phase(manufacturing.Config_Phase_value[p.String()])
}

func getCr50Phase(p inventory.SchedulableLabels_CR50_Phase) manufacturing.Config_CR50Phase {
	return manufacturing.Config_CR50Phase(manufacturing.Config_CR50Phase_value[p.String()])
}

func getCr50KeyEnv(p string) manufacturing.Config_CR50KeyEnv {
	switch p {
	case "prod":
		return manufacturing.Config_CR50_KEYENV_PROD
	case "dev":
		return manufacturing.Config_CR50_KEYENV_DEV
	default:
		return manufacturing.Config_CR50_KEYENV_INVALID
	}
}

func uploadMCToBq(ctx context.Context, mcs []*manufacturing.Config) error {
	project := "cros-lab-inventory"
	datasetID := "inventory"
	nowTime := time.Now().UTC()
+       table := fmt.Sprintf("manufacturing$%s", nowTime.Format("20060102"))
	client, err := bigquery.NewClient(ctx, project)
	if err != nil {
		return err
	}
	up := bq.NewUploader(ctx, client, datasetID, table)
	up.SkipInvalidRows = true
	up.IgnoreUnknownValues = true
	msgs := make([]proto.Message, 0, len(mcs))
	now, _ := ptypes.TimestampProto(nowTime)
	for _, dc := range mcs {
		msgs = append(msgs, &apibq.ManufacturingInventory{
			ManufacturingId: dc.GetManufacturingId().GetValue(),
			Config:          dc,
			UpdatedTime:     now,
		})
	}
	fmt.Println("going upload ", len(msgs))
	return up.Put(ctx, msgs...)
}
