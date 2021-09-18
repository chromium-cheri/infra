// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fake

import (
	"context"

	ufspb "infra/unifiedfleet/api/v1/models"

	"go.chromium.org/luci/common/errors"
)

// HwidClient mocks the hwid.ClientInterface
type HwidClient struct {
}

// GetMockDutLabel returns DutLabel with mock values
func GetMockDutLabel() *ufspb.DutLabel {
	return &ufspb.DutLabel{
		PossibleLabels: []string{
			"test-possible-1",
			"test-possible-2",
		},
		Labels: []*ufspb.DutLabel_Label{
			{
				Name:  "test-label-1",
				Value: "test-value-1",
			},
			{
				Name:  "sku",
				Value: "test-sku",
			},
			{
				Name:  "variant",
				Value: "test-variant",
			},
		},
	}
}

// GetMockHwidData returns HwidData with mock values
func GetMockHwidData() *ufspb.HwidData {
	return &ufspb.HwidData{
		Sku:     "test-sku",
		Variant: "test-variant",
	}
}

// QueryHwid mocks hwid.ClientInterface.QueryHwid()
func (hc *HwidClient) QueryHwid(ctx context.Context, hwid string) (*ufspb.DutLabel, error) {
	if hwid == "test" {
		return GetMockDutLabel(), nil
	}
	return &ufspb.DutLabel{}, errors.Reason("Unspecified mock hwid").Err()
}

// GetHwidDataV1 mocks hwid.ClientInterface.GetHwidDataV1()
func (hc *HwidClient) GetHwidDataV1(ctx context.Context, hwid string) (*ufspb.HwidData, error) {
	if hwid == "test" {
		return GetMockHwidData(), nil
	}
	return &ufspb.HwidData{}, errors.Reason("Unspecified mock hwid").Err()
}
