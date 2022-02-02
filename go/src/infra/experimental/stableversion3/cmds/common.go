// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/errors"
)

// CommonBase is the common base command for stableversion3 commands that interact with the
// local config file.
type commonBase struct {
	subcommands.CommandRunBase
	// Filepath is the path to the config file used to answer stable version queries.
	filepath string
}

// MergeKey merges keys into a combined key of the form a|b|c... .
func mergeKey(components []string) (string, error) {
	if len(components) == 0 {
		return "", errors.Reason("merge key: key cannot be empty").Err()
	}
	return strings.Join(components, "|"), nil
}
