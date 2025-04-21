// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ttcpclassescategorygenerator

import (
	"testing"

	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/testingtools"
)

func TestClassCategoryGenerator(t *testing.T) {
	args := []string{
		"testClassCategory.json",
		"testClassCategory.txt",
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/external/hwid_db/projects.yaml"),
	}
	args = append(args,
		testingtools.GetResourceGlobInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/external/hwid_db/v3/*.internal")...)
	mainInt(args)
}
