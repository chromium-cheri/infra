// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package capacity_test

import (
	"context"
	"testing"

	"cloud.google.com/go/bigquery"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"go.chromium.org/chromiumos/config/go/test/plan"

	"infra/cros/internal/bq/bqtest"
	"infra/cros/internal/testplan/capacity"
	dirmdpb "infra/tools/dirmd/proto"
	"infra/tools/dirmd/proto/chromeos"
)

func TestDirMetadatasUsingFile(t *testing.T) {
	ctx := context.Background()
	rows := []map[string]bigquery.Value{
		{
			"source": map[string]string{
				"git_host": "test-host",
			},
			"dir": "a/b",
			"team_specific_metadata": map[string]interface{}{
				"chromeos": map[string]interface{}{
					"cq": map[string]interface{}{
						"source_test_plans": []map[string]interface{}{
							{
								"test_plan_starlark_files": []map[string]interface{}{
									{
										"host":    "chrome-internal.googlesource.com",
										"project": "chromeos/config-internal",
										"path":    "testPlan1.star",
									},
								},
							},
						},
					},
				},
			},
		},
	}
	client := bqtest.NewFakeClient(rows)

	expected := []*dirmdpb.DirBQRow{
		{
			Source: &dirmdpb.Source{
				GitHost: "test-host",
			},
			Dir: "a/b",
			TeamSpecificMetadata: &dirmdpb.TeamSpecific{
				Chromeos: &chromeos.ChromeOS{
					Cq: &chromeos.ChromeOS_CQ{
						SourceTestPlans: []*plan.SourceTestPlan{
							{
								TestPlanStarlarkFiles: []*plan.SourceTestPlan_TestPlanStarlarkFile{
									{
										Host:    "chrome-internal.googlesource.com",
										Project: "chromeos/config-internal",
										Path:    "testPlan1.star",
									},
								},
							},
						},
					},
				},
			},
		},
	}
	messages, err := capacity.DirMetadatasUsingFile(ctx, client, "chrome-internal.googlesource.com", "chromeos/config-internal", "test/plans/v2/ctpv1_compatible/audio_cq.star")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(expected, messages, protocmp.Transform()); diff != "" {
		t.Errorf("DirMetadatasUsingFile returned unexpected diff (-want +got): %s", diff)
	}
}
