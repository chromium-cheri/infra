// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/output/null"
	"infra/libs/lineconfig"
)

type nullOutputFactory struct {
	// Empty
}

func (f *nullOutputFactory) GetOption(ocf *OutputConfigFlag) lineconfig.Option {
	return lineconfig.NewFlagOption("null", "Debug output that writes to STDOUT.", func() error {
		ocf.Factory = f
		return nil
	})
}

// Implements 'outputFactory.CreateOutput'
func (f *nullOutputFactory) CreateOutputProvider(c *BaseConfig) (output.MessageOutputProvider, error) {
	op := &null.NullOutputProvider{
		SessionId: c.GetSessionId(),
	}
	return op, nil
}
