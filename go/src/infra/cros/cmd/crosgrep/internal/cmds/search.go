// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"infra/cros/cmd/crosgrep/internal/base"

	"github.com/maruel/subcommands"
)

var Search = &subcommands.Command{
	UsageLine: `search`,
	ShortDesc: "Search for a given string in tasks",
	LongDesc:  "Search for a given string in tasks.",
}

type searchCmd struct {
	base.Command
	model string
}
