// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"strings"
)

// bannedTestFileWords is the list of words in test file names that indicate
// that the test file is likely to be unsafe to exclude. For example, it
// contains the main() function, or is dependency of another test file.
var bannedTestFileWords = []string{
	"base",
	"common",
	"helper",
	"launcher",
	"main",
	"run",
	"runner",
	"third_party",
	"util",

	// These are concrete test file names that have main() function.
	"gles2_cmd_decoder_unittest",
	"api_bindings_system_unittest",
	"media_router_integration_browsertest",
	"extension_settings_browsertest",
	"mojo_core_unittest",
}

// neverSkipTestFileRegexp is used in test file names query, using BigQuery.
// Note: BigQuery doesn't support [\b_] or (\b|_).
var neverSkipTestFileRegexp string = fmt.Sprintf(`(?i)[_\W^](%s)[_\W$]`, strings.Join(bannedTestFileWords, "|"))
