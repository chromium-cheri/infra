// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package manifestutil

import (
	"infra/cros/internal/repo"
)

// PinManifestFromManifest pins all projects in a manifest to the revisions listed
// for the same projects in a reference manifest.
// If a project does not exist in the reference manifest, it will not be changed.
// Path is used as the identifier for projects.
func PinManifestFromManifest(manifest, reference *repo.Manifest) *repo.Manifest {
	referenceProjectMap := make(map[string]*repo.Project)
	for _, project := range reference.Projects {
		referenceProjectMap[project.Path] = &project
	}

	for i := range manifest.Projects {
		if refProject, ok := referenceProjectMap[manifest.Projects[i].Path]; ok {
			manifest.Projects[i].Revision = refProject.Revision
		}
	}
	return manifest
}
