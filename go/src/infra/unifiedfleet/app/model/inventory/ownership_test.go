// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	ufspb "infra/unifiedfleet/api/v1/models"
	"testing"

	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/gae/service/datastore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPutOwnershipData(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)

	t.Run("add non-existent Bot ownership", func(t *testing.T) {
		ownershipData := &ufspb.OwnershipData{
			PoolName:         "pool1",
			SwarmingInstance: "test-swarming",
			SecurityLevel:    "untrusted",
			Customer:         "browser",
		}
		expectedName := "test"
		got, err := PutOwnershipData(ctx, ownershipData, expectedName)
		if err != nil {
			t.Fatalf("PutOwnershipData failed: %s", err)
		}
		if got.Name != expectedName {
			t.Errorf("PutOwnershipData returned unexpected name:\n%s", got.Name)
		}
		if got.PoolName != ownershipData.PoolName {
			t.Errorf("PutOwnershipData returned unexpected result for Pool Name:\n%v", got.PoolName)
		}
		if got.Customer != ownershipData.Customer {
			t.Errorf("PutOwnershipData returned unexpected result for Customer:\n%v", got.Customer)
		}
		if got.SecurityLevel != ownershipData.SecurityLevel {
			t.Errorf("PutOwnershipData returned unexpected result for Pool Name:\n%v", got.SecurityLevel)
		}
		if got.SwarmingInstance != ownershipData.SwarmingInstance {
			t.Errorf("PutOwnershipData returned unexpected result for Pool Name:\n%v", got.SwarmingInstance)
		}
	})

	t.Run("add existing Bot Ownership", func(t *testing.T) {
		ownershipData := &ufspb.OwnershipData{
			PoolName:         "pool1",
			SwarmingInstance: "test-swarming",
			SecurityLevel:    "untrusted",
			Customer:         "browser",
		}
		expectedName := "test"
		got, err := PutOwnershipData(ctx, ownershipData, expectedName)
		if err != nil {
			t.Fatalf("PutOwnershipData failed: %s", err)
		}

		updated_ownershipData := &ufspb.OwnershipData{
			PoolName:         "pool2",
			SwarmingInstance: "test-swarming",
			SecurityLevel:    "untrusted",
			Customer:         "flex",
		}
		// Update ownership
		got, err = PutOwnershipData(ctx, updated_ownershipData, expectedName)
		if err != nil {
			t.Fatalf("PutOwnershipData failed: %s", err)
		}
		if got.Name != expectedName {
			t.Errorf("PutOwnershipData returned unexpected name:\n%s", got.Name)
		}
		if got.PoolName != updated_ownershipData.PoolName {
			t.Errorf("PutOwnershipData returned unexpected result for Pool Name:\n%v", got.PoolName)
		}
		if got.Customer != updated_ownershipData.Customer {
			t.Errorf("PutOwnershipData returned unexpected result for Customer:\n%v", got.Customer)
		}
		if got.SecurityLevel != updated_ownershipData.SecurityLevel {
			t.Errorf("PutOwnershipData returned unexpected result for Pool Name:\n%v", got.SecurityLevel)
		}
		if got.SwarmingInstance != updated_ownershipData.SwarmingInstance {
			t.Errorf("PutOwnershipData returned unexpected result for Pool Name:\n%v", got.SwarmingInstance)
		}
	})

	t.Run("add empty bot name", func(t *testing.T) {
		_, err := PutOwnershipData(ctx, &ufspb.OwnershipData{}, "")
		if err == nil {
			t.Errorf("PutOwnershipData succeeded with empty name")
		}
		if c := status.Code(err); c != codes.Internal {
			t.Errorf("Unexpected error when calling PutOwnershipData: %s", err)
		}
	})
}

func TestGetOwnershipData(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)

	t.Run("get OwnershipData by existing ID", func(t *testing.T) {
		ownershipData := &ufspb.OwnershipData{
			PoolName:         "pool1",
			SwarmingInstance: "test-swarming",
			SecurityLevel:    "untrusted",
			Customer:         "browser",
		}
		expectedName := "test"
		_, err := PutOwnershipData(ctx, ownershipData, expectedName)
		if err != nil {
			t.Fatalf("PutOwnershipData failed: %s", err)
		}

		got, err := GetOwnershipData(ctx, expectedName)
		if err != nil {
			t.Fatalf("GetOwnershipData failed: %s", err)
		}
		if got.Name != expectedName {
			t.Errorf("GetOwnershipData returned unexpected Name:\n%s", got.Name)
		}
		if got.PoolName != ownershipData.PoolName {
			t.Errorf("PutOwnershipData returned unexpected result for Pool Name:\n%v", got.PoolName)
		}
		if got.Customer != ownershipData.Customer {
			t.Errorf("PutOwnershipData returned unexpected result for Customer:\n%v", got.Customer)
		}
		if got.SecurityLevel != ownershipData.SecurityLevel {
			t.Errorf("PutOwnershipData returned unexpected result for Pool Name:\n%v", got.SecurityLevel)
		}
		if got.SwarmingInstance != ownershipData.SwarmingInstance {
			t.Errorf("PutOwnershipData returned unexpected result for Pool Name:\n%v", got.SwarmingInstance)
		}
	})

	t.Run("get OwnershipData by non-existent ID", func(t *testing.T) {
		const expectedName = "test2"
		_, err := GetOwnershipData(ctx, expectedName)
		if err == nil {
			t.Errorf("GetOwnershipData succeeded with non-existent ID: %s", expectedName)
		}
		if c := status.Code(err); c != codes.NotFound {
			t.Errorf("Unexpected error when calling GetOwnershipData: %s", err)
		}
	})
}
