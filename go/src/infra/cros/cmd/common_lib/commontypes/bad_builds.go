// Copyright 2025 The Chromium Authors

// Use of this source code is governed by a BSD-style license that can be

// found in the LICENSE file.

// commontypes contains types common to many infra projects.

package commontypes

// A build will only be considered bad if it matches for the relevant

// board/model of the DUT. If board or model is not specified (i.e.

// empty string), it will be considered a match by default.

type BadBuild struct {
	Board string

	Model string

	Build string
}

// Wrapper for array of chrome os bad-builds so that it can be passed as prop.
type BadBuilds = struct {
	ChromeosBuilds []*BadBuild
}
