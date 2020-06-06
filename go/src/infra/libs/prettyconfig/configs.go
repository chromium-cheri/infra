// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package prettyconfig

import (
	pretty "github.com/kylelemons/godebug/pretty"
)

// PrettyConfig prettty config for recursive structures
var PrettyConfig = &pretty.Config{
	TrackCycles: true,
}

// PrettyConfigIgnoreUnexported pretty config for recursive structures with exclusion un-exported fields
var PrettyConfigIgnoreUnexported = &pretty.Config{
	IncludeUnexported: false,
	TrackCycles:       true,
}
