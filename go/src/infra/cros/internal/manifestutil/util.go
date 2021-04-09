// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package manifestutil contains various utility functions for manipulating
// manifests.
package manifestutil

import (
	"infra/cros/internal/repo"
)

func RepairLocalManfiestFromManifest(local, src *repo.Manifest) error {
	// projectMap maps project path to project revision.
	projectMap := make(map[string]string)
	for _, project := range src.Projects {
		projectMap[project.Path] = project.Revision
	}

	// For each project in the local manifest, if the project exists in
	// the src manifest, use the src manifest's revision.
	// Otherwise, ignore.
	for i, project := range local.Projects {
		revision, ok := projectMap[project.Path]
		if !ok {
			continue
		}
		local.Projects[i].Revision = revision
	}
}
