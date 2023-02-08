// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package shutil

import "strings"

// Join joins a command line args to a single string.
func Join(args []string) string {
    // TODO(ukai): Use appropriate quote for arg. This would make it easier to
    // debug, or rerun the same command. (Compared to strings.Join)
	return strings.Join(args, " ")
}
