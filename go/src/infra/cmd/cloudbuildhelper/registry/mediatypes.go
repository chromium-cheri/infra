// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registry

// See https://github.com/docker/distribution/blob/master/docs/spec/manifest-v2-2.md#media-types.
//
// Sorted by "likelihood" of being used in modern images.
var manifestMediaTypes = []string{
	"application/vnd.docker.distribution.manifest.v2+json",
	"application/vnd.docker.distribution.manifest.v1+json",
}

// knownManifestMediaType is true if mt is in manifestMediaTypes.
func knownManifestMediaType(mt string) bool {
	for _, known := range manifestMediaTypes {
		if mt == known {
			return true
		}
	}
	return false
}
