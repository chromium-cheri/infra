// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package computemapping

import (
	"context"
	"fmt"
	"infra/cros/internal/git"
	"infra/cros/internal/repo"
	"infra/tools/dirmd"
	"infra/tools/dirmd/cli/updater"
	dirmdpb "infra/tools/dirmd/proto"
	"path/filepath"
	"strings"
	"sync"

	"go.chromium.org/luci/common/sync/parallel"
)

// CommitAndMapping is the mapping computed for a repo at a given commit.
type CommitAndMapping struct {
	Commit  *updater.GitCommit
	Mapping *dirmd.Mapping
}

// ForFullCheckout computes a CommitAndMapping for every project in manifest.
// All default projects in the manifest must be synced. The CommitAndMapping
// is computed based off the checked out state of each project. Mappings are
// computed in parallel.
//
// src/chromium projects are skipped because the imports between DIR_METADATAs
// (e.g. mixins) generally don't work with the layout ChromeOS manifests use.
func ForFullCheckout(ctx context.Context, chromiumosCheckout string, manifest *repo.Manifest) ([]*CommitAndMapping, error) {
	commitAndMappings := make([]*CommitAndMapping, 0)
	mu := sync.Mutex{}

	// Create one task in the pool for each project in the manifest.
	if err := parallel.WorkPool(0, func(c chan<- func() error) {
		for _, project := range manifest.Projects {
			project := project
			if strings.Contains(project.Groups, "notdefault") || strings.HasPrefix(project.Path, "src/chromium") {
				continue
			}

			fullpath := filepath.Join(chromiumosCheckout, project.Path)

			c <- func() error {
				mapping, err := dirmd.ReadMapping(ctx, dirmdpb.MappingForm_COMPUTED, true, fullpath)
				if err != nil {
					return fmt.Errorf("failed reading project %q: %w", project.Name, err)
				}

				// Use git to get the current checked out sha, this isn't
				// available in the manifest.
				revision, err := git.GetGitRepoRevision(fullpath, "HEAD")
				if err != nil {
					return err
				}

				mu.Lock()
				defer mu.Unlock()
				commitAndMappings = append(commitAndMappings, &CommitAndMapping{
					Mapping: mapping,
					Commit: &updater.GitCommit{
						Host:    manifest.GetRemoteByName(project.RemoteName).Fetch,
						Project: project.Name,
						// Ref should be the name of the ref, e.g.
						// "refs/heads/main". Note that sometimes a project pins
						// a specific sha in the manifest, we still report this
						// as the ref.
						Ref: project.Revision,
						// Revision is the specific checked-out sha.
						Revision: revision,
					},
				})

				return nil
			}
		}
	}); err != nil {
		return nil, err
	}

	return commitAndMappings, nil
}
