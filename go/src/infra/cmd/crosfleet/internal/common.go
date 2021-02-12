// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"github.com/maruel/subcommands"
)

type CommonFlags struct {
	subcommands.CommandRunBase
}

func (c *CommonFlags) Init() {
}

func (c *CommonFlags) Parse() error {
	return nil
}
