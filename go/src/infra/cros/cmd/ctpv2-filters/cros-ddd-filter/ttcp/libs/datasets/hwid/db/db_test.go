// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package db

import (
	"testing"

	ttcpSyntax "go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/protos/ttcp/syntax"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/testingtools"
)

func TestHwidDb(t *testing.T) {
	modelIndexPath := testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/src/ttcp/libs/datasets/hwid/decoder/test_fixtures/projects.yaml")
	hwidDescritorPaths := []string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/src/ttcp/libs/datasets/hwid/decoder/test_fixtures/MODELX.internal"),
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/src/ttcp/libs/datasets/hwid/decoder/test_fixtures/MODELY.internal"),
	}

	hwidDb := InitializeHwidDb(
		HwidDbResources{
			DescriptorsPaths: hwidDescritorPaths,
			ProjectIndexPath: modelIndexPath,
		})

	categoriesAndClasses := &ttcpSyntax.Collection{
		Name:        "Test classes and categories",
		Description: `description`,
		Categories:  map[string]*ttcpSyntax.Category{},
		Classes:     map[string]*ttcpSyntax.Class{},
	}

	hwidDb.ExportCategories(categoriesAndClasses)
}
