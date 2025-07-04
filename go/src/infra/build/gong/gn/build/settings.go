// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"iter"

	"go.chromium.org/infra/build/gong/gn/resolve"
)

// Settings holds the settings for one toolchain invocation. There will be one
// Settings object for each toolchain type, each referring to the same
// BuildSettings object for shared stuff.
//
// The Toolchain object holds the set of stuff that is set by the toolchain
// declaration, which obviously needs to be set later when we actually parse
// the file with the toolchain declaration in it.
// TODO: rename this to something else, since build.BuildSettings would be better named build.Settings?
type Settings struct {
	buildSettings *BuildSettings
	baseConfig    *Scope
}

// NewSettings creates a new Settings.
func NewSettings(buildSettings *BuildSettings) *Settings {
	return &Settings{
		buildSettings: buildSettings,
	}
}

// NewNestedScope implements the resolve.ReadableScope interface.
func (s *Settings) NewNestedScope() resolve.MutableScope {
	return &Scope{
		Settings: s,
		values:   make(map[string]record),
	}
}

// HasValues implements the resolve.ReadableScope interface.
func (s *Settings) HasValues() bool {
	if s.baseConfig == nil {
		return false
	}
	return s.baseConfig.HasValues()
}

// Value implements the resolve.ReadableScope interface.
func (s *Settings) Value(ident string, markAsUsed bool) resolve.Value {
	if s.baseConfig == nil {
		return nil
	}
	return s.baseConfig.Value(ident, false)
}

// ValueWithScope implements the resolve.ReadableScope interface.
func (s *Settings) ValueWithScope(ident string, markAsUsed bool) (resolve.Value, resolve.ReadableScope) {
	if value := s.Value(ident, markAsUsed); value != nil {
		return value, s
	}
	return nil, nil
}

// ValueInCurrentScope implements the resolve.ReadableScope interface.
func (s *Settings) ValuesInCurrentScope() iter.Seq2[string, resolve.Value] {
	if s.baseConfig == nil {
		return func(yield func(string, resolve.Value) bool) {}
	}
	return s.baseConfig.ValuesInCurrentScope()
}

// ValuesInCurrentScope implements the resolve.ReadableScope interface.
func (s *Settings) ValueInCurrentScope(ident string, markAsUsed bool) resolve.Value {
	return s.Value(ident, markAsUsed)
}
