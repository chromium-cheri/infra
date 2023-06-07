// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package computemapping_test

import (
	"context"
	"infra/cros/internal/cmd"
	"infra/cros/internal/git"
	"infra/cros/internal/repo"
	"infra/cros/internal/testplan/computemapping"
	"infra/tools/dirmd"
	dirmdpb "infra/tools/dirmd/proto"
	"infra/tools/dirmd/proto/chromeos"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.chromium.org/chromiumos/config/go/test/plan"
	"google.golang.org/protobuf/testing/protocmp"
)

func TestForFullCheckout(t *testing.T) {
	ctx := context.Background()
	manifest := &repo.Manifest{
		Projects: []repo.Project{
			{
				Path:       "good_dirmd",
				Name:       "testproj",
				Revision:   "refs/heads/main",
				RemoteName: "cros",
			},
		},
		Remotes: []repo.Remote{
			{
				Name:  "cros",
				Fetch: "https://chromium.googlesource.com",
			},
		},
	}

	git.CommandRunnerImpl = &cmd.FakeCommandRunner{
		ExpectedCmd: []string{"git", "rev-parse", "HEAD"},
	}

	commitAndMappings, err := computemapping.ForFullCheckout(ctx, "../testdata", manifest)
	if err != nil {
		t.Fatal(err)
	}

	if len(commitAndMappings) != 1 {
		t.Fatalf("expected 1 CommitAndMapping, got %d", len(commitAndMappings))
	}

	expectedMapping := &dirmd.Mapping{
		Dirs: map[string]*dirmdpb.Metadata{
			"go/src/infra/cros/internal/testplan/testdata/good_dirmd": {
				Chromeos: &chromeos.ChromeOS{
					Cq: &chromeos.ChromeOS_CQ{
						SourceTestPlans: []*plan.SourceTestPlan{
							{
								TestPlanStarlarkFiles: []*plan.SourceTestPlan_TestPlanStarlarkFile{
									{
										Host:    "chromium.googlesource.com",
										Project: "repo1",
										Path:    "test1.star",
									},
									{
										Host:    "chromium.googlesource.com",
										Project: "repo2",
										Path:    "test2.star",
									},
								},
							},
						},
					},
				},
			},
		},
		Repos: map[string]*dirmdpb.Repo{".": {}},
	}

	if diff := cmp.Diff(
		expectedMapping.Proto(), commitAndMappings[0].Mapping.Proto(), protocmp.Transform(),
	); diff != "" {
		t.Errorf("unexpected diff in mapping (-want +got):\n%s", diff)
	}
}

func TestForFullCheckoutBadDirmd(t *testing.T) {
	ctx := context.Background()
	manifest := &repo.Manifest{
		Projects: []repo.Project{
			{
				Path:       "bad_dirmd",
				Name:       "testproj",
				Revision:   "refs/heads/main",
				RemoteName: "cros",
			},
		},
	}

	_, err := computemapping.ForFullCheckout(ctx, "../testdata", manifest)
	if err == nil {
		t.Error("expected error from ForFullCheckout")
	}
}

func TestForFullCheckoutSkipsNotDefault(t *testing.T) {
	ctx := context.Background()
	manifest := &repo.Manifest{
		Projects: []repo.Project{
			{
				Name:   "notdefaultproj",
				Groups: "notdefault,othergroup",
			},
		},
	}

	commitAndMappings, err := computemapping.ForFullCheckout(ctx, "../testdata", manifest)
	if err != nil {
		t.Fatal(err)
	}

	if len(commitAndMappings) != 0 {
		t.Fatalf("expected 0 CommitAndMappings, got %d", len(commitAndMappings))
	}
}

func TestForFullCheckoutSkipsChromium(t *testing.T) {
	ctx := context.Background()
	manifest := &repo.Manifest{
		Projects: []repo.Project{
			{
				Name: "chromiumproj",
				Path: "src/chromium/a/b",
			},
		},
	}

	commitAndMappings, err := computemapping.ForFullCheckout(ctx, "../testdata", manifest)
	if err != nil {
		t.Fatal(err)
	}

	if len(commitAndMappings) != 0 {
		t.Fatalf("expected 0 CommitAndMappings, got %d", len(commitAndMappings))
	}
}
