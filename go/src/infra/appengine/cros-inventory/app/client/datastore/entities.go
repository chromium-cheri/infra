// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastore

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// DeviceID represents the ID of a device.
type DeviceID string

const (
	// DeviceKind is the datastore entity kind for Device entities.
	DeviceKind string = "Device"
	// ServerKind is the datastore entity kind for server entities.
	ServerKind string = "Server"
)

// Device is a datastore entity that tracks a device.
type Device struct {
	_kind     string   `gae:"$kind,Device"`
	ID        DeviceID `gae:"$id"`
	Hostname  string
	LabConfig []byte `gae:",noindex"`
	Updated   time.Time
}

// Server is a datastore entity that tracks a server.
type Server struct {
	_kind        string `gae:"$kind,Server"`
	Hostname     string `gae:"$id"`
	ServerConfig []byte `gae:",noindex"`
}

// Equal estimates equality between servers.
func (d Server) Equal(v Server) bool {
	return d.Hostname == v.Hostname
}

// IDGenerator generates id for Device.
// The possibility that the generated UUIDs has 0.00000000006 (6 × 10−11)
// probability to be duplicated. Add hostname into the ID to reduce the
// possibility so that we can skip retrying generating IDs.
func IDGenerator(hostname string) string {
	return fmt.Sprintf("%s_%s", uuid.New().String(), hostname)
}
