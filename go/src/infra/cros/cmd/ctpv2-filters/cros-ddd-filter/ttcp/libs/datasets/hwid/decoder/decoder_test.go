// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package decoder

import (
	"testing"

	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/datasets/hwid/db"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/testingtools"
)

func TestDecoder(t *testing.T) {
	hwidResc := db.HwidDbResources{
		DescriptorsPaths: []string{
			testingtools.GetResourceInTestDir(t, "/test_fixtures/MODELX.internal"),
			testingtools.GetResourceInTestDir(t, "/test_fixtures/MODELY.internal"),
		},
		ProjectIndexPath: testingtools.GetResourceInTestDir(t, "/test_fixtures/projects.yaml"),
	}

	hwidDb := db.InitializeHwidDb(hwidResc)
	_, err := DecodeHwid("MODELX 843902", hwidDb)
	testingtools.IsNilOrInvalid(t, err)
}
