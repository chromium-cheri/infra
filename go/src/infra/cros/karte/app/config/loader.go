// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"fmt"
	"sync"
)

// The Loader interface describes things that know how to atomically load a config
// or atomically return the current value without attempting to reread it.
type Loader struct {
	configPath string
	mu         sync.Mutex
	lastGood   *Config
}

// NewLoader creates a loader pointed at a particular config path.
func NewLoader(configPath string) *Loader {
	var loader Loader
	loader.configPath = configPath
	return &loader
}

// Load loads, validates, atomically stores and returns a config.
func (l *Loader) Reload() error {
	return fmt.Errorf("not yet implemented")
}

// Config returns the last known good value or an error if the value can't be read or has
// the wrong type.
func (l *Loader) Config() (*Config, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.lastGood == nil {
		return nil, fmt.Errorf("config not yet loaded")
	}
	return l.lastGood, nil
}
