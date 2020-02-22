// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package snapshot

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	ts "github.com/golang/protobuf/ptypes/timestamp"
	"github.com/google/go-cmp/cmp"
	apibq "infra/appengine/cros/lab_inventory/api/bigquery"
	"infra/libs/cros/lab_inventory/datastore"
)

// datetime is a convenient timestamp format for tests
const datetime = "2006-01-02 15:04:05"

var testTruncateTimeToGSTDayData = []struct {
	in  string
	tz  string
	out string
}{
	{
		"2015-01-02 15:04:05",
		"America/Los_Angeles",
		"2015-01-02 00:00:00",
	},
	{
		"2015-01-02 00:00:00",
		"America/Los_Angeles",
		"2015-01-02 00:00:00",
	},
}

// TestTruncateTimeToGSTDay tests rounding timestamps down to midnight on the current GST day.
func TestTruncateTimeToGSTDay(t *testing.T) {
	t.Parallel()
	for _, tt := range testTruncateTimeToGSTDayData {
		name := fmt.Sprintf("%s at %s", tt.in, tt.tz)
		t.Run(name, func(t *testing.T) {
			expected := stringToTimeOrPanic(tt.out, tt.tz)
			actual := truncateTimeToGSTDay(stringToTimeOrPanic(tt.in, tt.tz))
			diff := cmp.Diff(expected, actual)
			if diff != "" {
				msg := fmt.Sprintf("name (%s): unexpected diff (%s)", name, diff)
				t.Errorf(msg)
			}
		})
	}
}

type convertAllDevicesArgs struct {
	attemptID   string
	currentTime string
	allDevices  datastore.DeviceOpResults
}

var testConvertAllDevicesToSnapshotItemsData = []struct {
	name string
	in   convertAllDevicesArgs
	out  []proto.Message
}{
	{
		"empty devices",
		convertAllDevicesArgs{
			"349c8a3f-f38d-4bb5-be54-f2049ffa881e",
			"2023-04-05 03:20:45",
			[]datastore.DeviceOpResult{},
		},
		[]proto.Message{},
	},
	{
		"single device",
		convertAllDevicesArgs{
			"63cd1de1-efc9-40b3-92c4-ee55077280ad",
			"2023-04-05 03:20:45",
			[]datastore.DeviceOpResult{
				{
					Entity: &datastore.DeviceEntity{
						ID:       "7ec9f9ec-75c3-428f-80ef-83feb56720b4",
						Hostname: "fake-hostname--c04dfc0b-79c8-4a2c-90fc-18846b92c422",
					},
				},
			},
		},
		[]proto.Message{
			&apibq.SnapshotItem{
				SnapshotAttempt: "63cd1de1-efc9-40b3-92c4-ee55077280ad",
				Date:            secondsToTimestampOrPanic(1680690045),
				Collected:       secondsToTimestampOrPanic(1680678000),
				BotId:           "fake-hostname--c04dfc0b-79c8-4a2c-90fc-18846b92c422",
				DutId:           "7ec9f9ec-75c3-428f-80ef-83feb56720b4",
			},
		},
	},
}

func TestConvertAllDevicesToSnapshotItems(t *testing.T) {
	t.Parallel()
	for _, tt := range testConvertAllDevicesToSnapshotItemsData {
		t.Run(tt.name, func(t *testing.T) {
			attemptID := tt.in.attemptID
			currentTime := stringToTimeOrPanic(tt.in.currentTime, "America/Los_Angeles")
			allDevices := tt.in.allDevices
			actual := ConvertAllDevicesToSnapshotItems(attemptID, currentTime, allDevices)
			expected := tt.out
			diff := cmp.Diff(expected, actual)
			if diff != "" {
				msg := fmt.Sprintf("name (%s): unexpected diff (%s)", tt.name, diff)
				t.Errorf(msg)
			}
		})
	}
}

// stringToTimeOrPanic converts a string to a time at a time zone.
func stringToTimeOrPanic(in string, tzName string) time.Time {
	tz, err := time.LoadLocation(tzName)
	if err != nil {
		panic(err)
	}
	out, err := time.ParseInLocation(datetime, in, tz)
	if err != nil {
		panic(err)
	}
	return out
}

func secondsToTimestampOrPanic(seconds int64) *ts.Timestamp {
	out, err := ptypes.TimestampProto(time.Unix(seconds, 0))
	if err != nil {
		panic(err)
	}
	return out
}

func unmarshalOrPanic(content string, dest interface{}) {
	if err := json.Unmarshal([]byte(content), dest); err != nil {
		panic(err.Error())
	}
}
