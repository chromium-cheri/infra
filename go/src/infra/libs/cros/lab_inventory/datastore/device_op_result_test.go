// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package datastore

import (
	"fmt"
	"testing"
	"time"

	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/timestamp"
	"github.com/google/go-cmp/cmp"

	apibq "infra/appengine/cros/lab_inventory/api/bigquery"
)

var testToLabInventoryData = []struct {
	name   string
	in     *DeviceOpResult
	out    *apibq.LabInventory
	isGood bool
}{
	{
		"empty",
		nil,
		nil,
		false,
	},
	{
		"just timestamp",
		&DeviceOpResult{
			Timestamp: time.Unix(42, 67),
		},
		&apibq.LabInventory{
			UpdatedTime: timestampOrPanic(time.Unix(42, 67)),
		},
		true,
	},
}

func TestToLabInventory(t *testing.T) {
	t.Parallel()
	for _, tt := range testToLabInventoryData {
		t.Run(tt.name, func(t *testing.T) {
			out, err := tt.in.ToLabInventory()
			isGood := err == nil
			if isGood != tt.isGood {
				t.Errorf("error mismatch: expected (%v) got (%v) err was (%#v)", tt.isGood, isGood, err)
			}
			diff := cmp.Diff(tt.out, out)
			if diff != "" {
				msg := fmt.Sprintf("unexpected diff (%s)", diff)
				t.Errorf("%s", msg)
			}
		})
	}
}

var testToLabInventorySeqData = []struct {
	name   string
	in     DeviceOpResults
	out    []*apibq.LabInventory
	isGood bool
}{
	{
		"nil is failure",
		DeviceOpResults(nil),
		nil,
		false,
	},
	{
		"empty successfully produces nothing",
		DeviceOpResults([]DeviceOpResult{}),
		[]*apibq.LabInventory{},
		true,
	},
	{
		"just timestamp",
		[]DeviceOpResult{
			{
				Timestamp: time.Unix(42, 67),
			},
		},
		[]*apibq.LabInventory{
			{
				UpdatedTime: timestampOrPanic(time.Unix(42, 67)),
			},
		},
		true,
	},
}

func TestToLabInventorySeq(t *testing.T) {
	t.Parallel()
	for _, tt := range testToLabInventorySeqData {
		t.Run(tt.name, func(t *testing.T) {
			out, err := tt.in.ToLabInventorySeq()
			isGood := err == nil
			if isGood != tt.isGood {
				t.Errorf("error mismatch: expected (%v) got (%v) err was (%#v)", tt.isGood, isGood, err)
			}
			diff := cmp.Diff(tt.out, out)
			if diff != "" {
				msg := fmt.Sprintf("unexpected diff (%s)", diff)
				t.Errorf("%s", msg)
			}
		})
	}
}

func timestampOrPanic(t time.Time) *timestamp.Timestamp {
	out, err := ptypes.TimestampProto(t)
	if err != nil {
		panic(err)
	}
	return out
}
