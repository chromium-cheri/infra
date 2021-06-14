// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package configuration

import (
	"testing"

	"github.com/golang/protobuf/proto"
	"github.com/google/go-cmp/cmp"
	"go.chromium.org/chromiumos/infra/proto/go/manufacturing"
	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/gae/service/datastore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"
)

var fakeManufacturingConfig = &manufacturing.Config{
	ManufacturingId: &manufacturing.ConfigID{
		Value: "FAKE AB1-CD2-EF3-GH4-IJ5",
	},
	DevicePhase: manufacturing.Config_PHASE_PVT,
	Cr50Phase:   manufacturing.Config_CR50_PHASE_PVT,
	Cr50KeyEnv:  manufacturing.Config_CR50_KEYENV_PROD,
	WifiChip:    "test_wifichip",
	HwidComponent: []string{
		"battery/testbattery",
		"storage/teststorage",
	},
}

var fakeManufacturingConfigUpdate = &manufacturing.Config{
	ManufacturingId: &manufacturing.ConfigID{
		Value: "FAKE AB1-CD2-EF3-GH4-IJ5",
	},
	DevicePhase: manufacturing.Config_PHASE_PVT,
	Cr50Phase:   manufacturing.Config_CR50_PHASE_PVT,
	Cr50KeyEnv:  manufacturing.Config_CR50_KEYENV_PROD,
	WifiChip:    "test_wifichip",
	HwidComponent: []string{
		"battery/testbattery",
		"storage/teststorage2",
		"touchpad/testtouchpad",
	},
}

var fakeManufacturingConfigNoID = &manufacturing.Config{
	ManufacturingId: &manufacturing.ConfigID{
		Value: "",
	},
}

func TestUpdateManufacturingConfig(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)

	t.Run("update non-existent ManufacturingConfig", func(t *testing.T) {
		want := proto.Clone(fakeManufacturingConfig).(*manufacturing.Config)
		got, err := UpdateManufacturingConfig(ctx, want)
		if err != nil {
			t.Fatalf("UpdateManufacturingConfig failed: %s", err)
		}
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("UpdateManufacturingConfig returned unexpected diff (-want +got):\n%s", diff)
		}
	})

	t.Run("update existent ConfigBundle", func(t *testing.T) {
		mc2 := proto.Clone(fakeManufacturingConfig).(*manufacturing.Config)
		mc2Update := proto.Clone(fakeManufacturingConfigUpdate).(*manufacturing.Config)

		// Insert mc2 into datastore
		_, _ = UpdateManufacturingConfig(ctx, mc2)

		// Update mc2
		got, err := UpdateManufacturingConfig(ctx, mc2Update)
		if err != nil {
			t.Fatalf("UpdateManufacturingConfig failed: %s", err)
		}
		if diff := cmp.Diff(mc2Update, got, protocmp.Transform()); diff != "" {
			t.Errorf("UpdateManufacturingConfig returned unexpected diff (-want +got):\n%s", diff)
		}
	})

	t.Run("update ConfigBundle with invalid IDs", func(t *testing.T) {
		mc3 := proto.Clone(fakeManufacturingConfigNoID).(*manufacturing.Config)
		got, err := UpdateManufacturingConfig(ctx, mc3)
		if err == nil {
			t.Errorf("UpdateManufacturingConfig succeeded with empty IDs")
		}
		if c := status.Code(err); c != codes.Internal {
			t.Errorf("Unexpected error when calling UpdateManufacturingConfig: %s", err)
		}

		var mcNil *manufacturing.Config = nil
		if diff := cmp.Diff(mcNil, got); diff != "" {
			t.Errorf("UpdateManufacturingConfig returned unexpected diff (-want +got):\n%s", diff)
		}
	})
}

func TestGetManufacturingConfig(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)

	t.Run("get ConfigBundle by existing ID", func(t *testing.T) {
		want := proto.Clone(fakeManufacturingConfig).(*manufacturing.Config)
		_, err := UpdateManufacturingConfig(ctx, want)
		if err != nil {
			t.Fatalf("UpdateManufacturingConfig failed: %s", err)
		}

		got, err := GetManufacturingConfig(ctx, "FAKE AB1-CD2-EF3-GH4-IJ5")
		if err != nil {
			t.Fatalf("GetManufacturingConfig failed: %s", err)
		}
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("GetManufacturingConfig returned unexpected diff (-want +got):\n%s", diff)
		}
	})

	t.Run("get ConfigBundle by non-existent ID", func(t *testing.T) {
		id := "FAKE2 AB1-CD2-EF3-GH4-IJ5"
		_, err := GetManufacturingConfig(ctx, id)
		if err == nil {
			t.Errorf("GetManufacturingConfig succeeded with non-existent ID: %s", id)
		}
		if c := status.Code(err); c != codes.NotFound {
			t.Errorf("Unexpected error when calling GetManufacturingConfig: %s", err)
		}
	})
}
