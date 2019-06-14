// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package integration

import (
	"infra/cmd/cros_test_platform/client"
	"infra/cmd/cros_test_platform/internal/testutils"
	"path/filepath"
	"testing"

	"go.chromium.org/chromiumos/infra/proto/go/chromite/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"

	"github.com/kylelemons/godebug/pretty"
)

func TestEnumerateStep(t *testing.T) {
	dir, cleanup := testutils.CreateTempDirOrDie(t)
	defer cleanup()

	a := client.Args{
		Step:       client.Enumerate,
		InputJSON:  filepath.Join(dir, "input.json"),
		OutputJSON: filepath.Join(dir, "output.json"),
	}
	c := client.Command(&a)
	testutils.WriteProtoJSONOrDie(a.InputJSON, &steps.EnumerationRequest{
		Metadata: &test_platform.Request_Params_Metadata{
			// TODO:FIXME. Files in gs://chromeos-image-archive dissapear after 6 months.
			// Instead dump some publicly available artifact in a different bucket forever.
			TestMetadataUrl: "gs://chromeos-image-archive/atlas-release/R76-12237.0.0",
		},
		Tests: []*test_platform.Request_Test{
			{Name: "dummy_Pass"},
		},
	})

	if err := c.Run(); err != nil {
		t.Fatalf("run cros_test_platform: %s", err)
	}

	want := steps.EnumerationResponse{
		AutotestTests: []*api.AutotestTest{
			{Name: "dummy_Pass", AllowRetries: true, MaxRetries: 1},
		},
	}
	var got steps.EnumerationResponse
	if err := testutils.ReadProtoJSON(a.OutputJSON, &got); err != nil {
		t.Fatalf("read output: %s", err)
	}
	if diff := pretty.Compare(want, got); diff != "" {
		t.Errorf("output differs, -want +got: %s", diff)
	}
}
