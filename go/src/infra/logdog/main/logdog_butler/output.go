// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"infra/logdog/core/butler/output"
	"infra/libs/lineconfig"
)

type outputFactory interface {
	GetOption(*OutputConfigFlag) lineconfig.Option
	CreateOutputProvider(c *BaseConfig) (output.MessageOutputProvider, error)
}

// A ConfigFlag instance that produces a MessageOutput instance when run.
type OutputConfigFlag struct {
	lineconfig.DefaultConfigFlag

	// The instantiated MessageOutput
	Factory outputFactory
}

// Adds an output factory to this OutputConfigFlag instance.
func (ocf *OutputConfigFlag) AddFactory(f outputFactory) {
	ocf.Options = append(ocf.Options, f.GetOption(ocf))
}

// Global store of registered output options. This will be
// conditionally-compiled based on build tags.
var outputFactories []outputFactory

// Registers a new output option. This is meant to be called by 'init()' methods
// of each option.
func registerOutputFactory(f outputFactory) {
	outputFactories = append(outputFactories, f)
}

// Returns a slice of registered output options.
func getOutputFactories() []outputFactory {
	return outputFactories
}
