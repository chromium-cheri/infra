// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"time"
)

// DeviceLeaseRecordData is used to pass data to the HTML template.
type DeviceLeaseRecordData struct {
	Records []DeviceLeaseRecord
}

// visit contains a single row from the visits table in the database.
// Each visit includes a timestamp.
type DeviceLeaseRecord struct {
	Id              string
	IdempotencyKey  string
	DeviceId        string
	DeviceAddress   string
	DeviceType      string
	OwnerId         string
	LeasedTime      time.Time
	ReleasedTime    time.Time
	ExpirationTime  time.Time
	LastUpdatedTime time.Time
}
