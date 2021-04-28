// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"flag"
	"fmt"
	"sync/atomic"
)

// The Loader interface describes things that know how to atomically load a config
// Or atomically return the current value without attempting to reread it.
type Loader interface {
	Load() (*Config, error)
	Config() (*Config, error)
}

// loaderImpl contains a path to the file to read and an atomic state that
// contains the last good value
type loaderImpl struct {
	configPath string
	lastGood   atomic.Value
}

// NewLoader creates a loader pointed at a particular config path.
func NewLoader(configPath string) Loader {
	loader := loaderImpl{}
	loader.configPath = configPath
	return &loader
}

// NewLoaderFromFlags creates a loader pointed at a config path specified
// on the command line.
func NewLoaderFromFlags() Loader {
	fs := flag.CommandLine
	loader := loaderImpl{}
	fs.StringVar(&loader.configPath, "karte-config", "", "Path to Karte config file")
	return &loader
}

// Load loads, validates, atomically stores and returns a config.
func (l *loaderImpl) Load() (*Config, error) {
	return nil, fmt.Errorf("not yet implemented")
}

// Config returns the last known good value or an error if the value can't be read or has
// the wrong type.
func (l *loaderImpl) Config() (*Config, error) {
	val := l.lastGood.Load()
	if val == nil {
		return nil, fmt.Errorf("failed to read config")
	}
	cfg, ok := val.(*Config)
	if !ok {
		return nil, fmt.Errorf("atomic config val has bad type")
	}
	return cfg, nil
}
