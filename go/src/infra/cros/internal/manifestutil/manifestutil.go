// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package manifestutil

import (
	"fmt"
	"strings"

	"infra/cros/internal/repo"
)

// PinManifestFromManifest pins all projects in a manifest to the revisions listed
// for the same projects in a reference manifest.
// If a project does not exist in the reference manifest, it will not be changed.
// Path is used as the identifier for projects.
func PinManifestFromManifest(manifest, reference *repo.Manifest) error {
	missingProjects := []string{}

	referenceProjectMap := make(map[string]*repo.Project)
	for _, project := range reference.Projects {
		referenceProjectMap[project.Path] = &project
	}

	for i := range manifest.Projects {
		if refProject, ok := referenceProjectMap[manifest.Projects[i].Path]; ok {
			manifest.Projects[i].Revision = refProject.Revision
		} else {
			missingProjects = append(missingProjects, manifest.Projects[i].Path)
		}
	}
	if len(missingProjects) > 0 {
		return fmt.Errorf("reference manifest missing projects %s", strings.Join(missingProjects, ","))
	}
	return nil
}
