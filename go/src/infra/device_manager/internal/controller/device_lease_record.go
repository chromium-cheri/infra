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

// DeviceLeaseRecord contains a single row from the DeviceLeaseRecords table in
// the database.
type DeviceLeaseRecord struct {
	ID              string
	IdempotencyKey  string
	DeviceID        string
	DeviceAddress   string
	DeviceType      string
	OwnerID         string
	LeasedTime      time.Time
	ReleasedTime    time.Time
	ExpirationTime  time.Time
	LastUpdatedTime time.Time
}
