// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastore

import (
	"fmt"
	"strings"
	"time"

	"go.chromium.org/gae/service/datastore"
)

// DeviceEntityID represents the ID of a device. We perfer use asset id as the id.
type DeviceEntityID string

// DeviceKind is the datastore entity kind for Device entities.
const DeviceKind string = "Device"

// DeviceEntity is a datastore entity that tracks a device.
type DeviceEntity struct {
	_kind     string         `gae:"$kind,Device"`
	ID        DeviceEntityID `gae:"$id"`
	Hostname  string
	LabConfig []byte `gae:",noindex"`
	Updated   time.Time
	Parent    *datastore.Key `gae:"$parent"`
}

func (e DeviceEntity) String() string {
	return fmt.Sprintf("<%s:%s>", e.Hostname, e.ID)
}

// DeviceEntities is a list of DeviceEntity.
type DeviceEntities []DeviceEntity

func (entities DeviceEntities) String() string {
	entityStrings := make([]string, len(entities))
	for i, e := range entities {
		entityStrings[i] = fmt.Sprintf("%v", e)
	}
	return strings.Join(entityStrings, ", ")
}
