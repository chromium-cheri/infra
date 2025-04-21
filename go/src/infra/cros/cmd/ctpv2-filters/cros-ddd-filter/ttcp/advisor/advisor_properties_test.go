// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/testingtools"
)

var propertiesTests = []struct {
	testName string
	args     []string
}{
	{
		"propertiesAllOptions",
		[]string{
			"properties",
			"--hwid", "hwid='BLOOGUARD C5B-A2E-C3F-V4J-T52'",
			"--outpath", "properties_outpath.json",
		},
	},
	{
		"propertiesNoOutPath",
		[]string{
			"properties",
			"--hwid", "hwid='BLOOGUARD C5B-A2E-C3F-V4J-T52'",
		},
	},
}

func TestAdvisorPropertiesInventory(t *testing.T) {
	for _, tt := range propertiesTests {
		t.Run(tt.testName, func(t *testing.T) {
			args := tt.args
			args = append(args, "--index")
			args = append(args,
				testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/external/hwid_db/projects.yaml"))
			args = append(args, "--dbpaths")
			args = append(args,
				testingtools.GetResourceGlobInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/external/hwid_db/v3/*.internal")...)
			mainInt(args)
		})
	}
}
