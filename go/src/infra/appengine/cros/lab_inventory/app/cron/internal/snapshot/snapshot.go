// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package snapshot

import (
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"

	apibq "infra/appengine/cros/lab_inventory/api/bigquery"
	"infra/libs/cros/lab_inventory/datastore"
)

var losAngelesTZ = getLosAngelesTZ()

// ConvertAllDevicesToSnapshotItems takes a list of devices taken from the inventory
// and converts it into a format that can be uploaded to bigquery.
func ConvertAllDevicesToSnapshotItems(attemptID string, currentTime time.Time, allDevices datastore.DeviceOpResults) []proto.Message {
	collectionTime, _ := ptypes.TimestampProto(currentTime)
	today, _ := ptypes.TimestampProto(truncateTimeToGSTDay(currentTime))

	msgs := make([]proto.Message, len(allDevices))

	for i, d := range allDevices {
		msgs[i] = &apibq.SnapshotItem{
			SnapshotAttempt: attemptID,
			Date:            collectionTime,
			Collected:       today,
			BotId:           d.Entity.Hostname,
			DutId:           string(d.Entity.ID),
		}
	}

	return msgs
}

// getLosAngelesTZ gets the Google Standard Time time zone.
// Day boundaries for the purposes of reporting and analysis are
// determined using this time zone.
func getLosAngelesTZ() *time.Location {
	tz, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		panic("Los Angeles time zone does not exist.")
	}
	return tz
}

// truncateTimeToGSTDay rounds a given timestamp to a timestamp that is a day in
// GST (America/Los_Angeles)
func truncateTimeToGSTDay(t time.Time) time.Time {
	timestamp := t.In(losAngelesTZ)
	year := timestamp.Year()
	month := timestamp.Month()
	day := timestamp.Day()
	return time.Date(year, month, day, 0, 0, 0, 0, losAngelesTZ)
}
