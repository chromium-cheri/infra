// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"testing"

	ufspb "infra/unifiedfleet/api/v1/models"

	"github.com/google/go-cmp/cmp"
)

// TestGetFreeIPSimple tests getting a free IP address form a mostly empty Vlan.
func TestGetFreeIPSimple(t *testing.T) {
	t.Parallel()

	ctx := testingContext()

	_, err := CreateVlan(ctx, &ufspb.Vlan{
		Name:        "fake-vlan",
		VlanAddress: "192.64.0.0/24",
	})
	if err != nil {
		t.Fatal(err)
	}

	res, err := getFreeIP(ctx, "fake-vlan", 1)
	if err != nil {
		t.Error(err)
	}
	if len(res) != 1 {
		t.Errorf("res has bad length %d: %#v", len(res), res)
	}

	if diff := cmp.Diff(res[0].GetIpv4Str(), "192.64.0.11"); diff != "" {
		t.Errorf("unexpected diff (-want +got): %s", diff)
	}
}
