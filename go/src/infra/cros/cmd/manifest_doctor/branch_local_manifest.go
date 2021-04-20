// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"fmt"

	"infra/cros/internal/branch"
	"infra/cros/internal/git"
	"infra/cros/internal/manifestutil"
	"infra/cros/internal/osutils"
	"infra/cros/internal/repo"
)

const (
	// Default location of manifest-internal project.
	manifestInternalProject = "manifest-internal"
)

// BranchLocalManifests is responsible for doing the actual work of local manifest branching.
func BranchLocalManifests(checkout string, projects []string, minMilestone int) error {
	branches, err := branch.BranchesAfterMilestone(checkout, minMilestone)
	if err != nil {
		return err
	}

	manifestInternalPath := fmt.Sprintf("%s/%s", checkout, manifestInternalProject)
	if !osutils.PathExists(manifestInternalPath) {
		return fmt.Errorf("manifest-internal checkout not found at %s", manifestInternalPath)
	}

	for _, branch := range branches {
		// Checkout appropriate branch in sentinel project.
		if err := git.Checkout(manifestInternalPath, branch); err != nil {
			return err
		}

		// Read reference manifest.
		referencePath := manifestInternalPath + "/default.xml"
		referenceManifest, err := repo.LoadManifestFromFileWithIncludes(referencePath)
		if err != nil {
			return err
		}

		for _, path := range projects {
			projectPath := fmt.Sprintf("%s/%s", checkout, path)
			if !osutils.PathExists(projectPath) {
				return fmt.Errorf("project path %s does not exist", projectPath)
			}

			// TODO: fetch + checkout appropriate branch

			localManifestPath := projectPath + "/local_manifest.xml"
			localManifest, err := repo.LoadManifestFromFile(localManifestPath)
			if err != nil {
				return err
			}

			if err := manifestutil.PinManifestFromManifest(&localManifest, referenceManifest); err != nil {
				return err
			}

			if err := repo.UpdateManifestElementsInFile(localManifestPath, &localManifest); err != nil {
				return err
			}

			// TODO: Git commit/upload
		}
	}
	return nil
}
