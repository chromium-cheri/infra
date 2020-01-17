// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package querygs

import (
	"fmt"

	"go.chromium.org/luci/common/gcloud/gs"

	gslib "infra/cmd/stable_version2/internal/gs"
)

// ValidationResult is a summary of the result of validating a stable version config file.
type ValidationResult struct {
	// MissingBoards are the boards that don't have a metadata file in google storage
	MissingBoards []string `json:"missing_boards"`
	// FailedToLookup are board/model pairs that aren't present in the descriptions fetched from Google Storage.
	// For instance, labstations are not on this list.
	FailedToLookup []string `json:"failed_to_lookup"`
	// InvalidVersions is the list of entries where the version in the config file does not match Google Storage.
	InvalidVersions []string `invalid_versions:"errors"`
}

type downloader func(gsPath gs.Path) ([]byte, error)

// Reader reads metadata.json files from google storage and caches the result.
type Reader struct {
	dld   downloader
	cache map[string]map[string]string
}

// maybeDownloadFile fetches a metadata.json corresponding to a buildTarget and version if it doesn't already exist in the cache.
func (r *Reader) maybeDownloadFile(buildTarget string, crosVersion string) error {
	if r.cache == nil {
		r.cache = make(map[string]map[string]string)
	}
	if _, ok := r.cache[buildTarget]; ok {
		return nil
	}
	// TODO(gregorynisbet): extend gslib with function to get path
	remotePath := gs.Path(fmt.Sprintf("gs://chromeos-image-archive/%s-release/%s/metadata.json", buildTarget, crosVersion))
	contents, err := (r.dld)(remotePath)
	if err != nil {
		return fmt.Errorf("Reader::maybeDownloadFile: fetching file: %s", err)
	}
	fws, err := gslib.ParseMetadata(contents)
	if err != nil {
		return fmt.Errorf("Reader::maybeDownloadFile: parsing metadata.json: %s", err)
	}
	// TODO(gregorynisbet): Consider throwing an error or panicking if we encounter
	// a duplicate when populating the cache.
	for _, fw := range fws {
		buildTarget := fw.GetKey().GetBuildTarget().GetName()
		model := fw.GetKey().GetModelId().GetValue()
		version := fw.GetVersion()
		if _, ok := r.cache[buildTarget]; !ok {
			r.cache[buildTarget] = make(map[string]string)
		}
		r.cache[buildTarget][model] = version
	}
	return nil
}
