// Copyright 2020 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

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
