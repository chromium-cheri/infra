// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/testingtools"
)

func TestDocGen(t *testing.T) {
	mainInt([]string{
		"doc.md",
		"graph.png",
		testingtools.GetResourceInWorkspaceDir(t, "/graphviz/bin/dot"),
		"protos/ttcp/syntax/syntax.proto",
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/protos/ttcp/syntax/ttcp_syntax_proto-descriptor-set.proto.bin"),
	})
}
