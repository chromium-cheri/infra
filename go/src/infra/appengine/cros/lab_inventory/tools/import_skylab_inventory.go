// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"cloud.google.com/go/bigquery"
	"context"
	"fmt"
	"github.com/golang/protobuf/proto"
	//"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/bq"
	//apibq "infra/appengine/cros/lab_inventory/api/bigquery"
	"infra/libs/skylab/inventory"
	"log"
	//"time"
)

func dumpSkylab(duts []*inventory.DeviceUnderTest) error {
	ctx := context.Background()
	if err := uploadSkylabInventoryToBq(ctx, duts); err != nil {
		log.Fatalf("upload error %s", err)
	}
	return nil
}

func uploadSkylabInventoryToBq(ctx context.Context, duts []*inventory.DeviceUnderTest) error {
	project := "cros-lab-inventory"
	datasetID := "inventory"
	table := "lab"
	client, err := bigquery.NewClient(ctx, project)
	if err != nil {
		return err
	}
	up := bq.NewUploader(ctx, client, datasetID, table)
	up.SkipInvalidRows = true
	up.IgnoreUnknownValues = true
	msgs := make([]proto.Message, 0, len(duts))
	// now, _ := ptypes.TimestampProto(time.Now().UTC())
	// for id, dc := range duts {
	// 	msgs = append(msgs, &apibq.DeviceConfigInventory{
	// 		UpdatedTime: now,
	// 	})
	// }
	fmt.Println("going upload ", len(msgs))
	return up.Put(ctx, msgs...)
}
