// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package generators

import (
	"strings"

	"go.chromium.org/luci/common/system/environ"
)

// Platforms is the cross-compile platform tuple.
type Platforms struct {
	Build  Platform
	Host   Platform
	Target Platform
}

// Platform defines the environment outside the build system, which can't be
// identified in the environment variables or commands, but will affect the
// outputs. Platform must includes operationg system and architecture, but
// also support any attributes that may affect the results (e.g. glibcABI).
type Platform struct {
	// (ab)use the Env implementation since it's almost same as the key-value
	// platform attributes.
	attributes environ.Env
}

func NewPlatform() Platform {
	return Platform{attributes: environ.New(nil)}
}

// Get(...) will return the value of the attribute
func (p Platform) Get(key string) string {
	return p.attributes.Get(key)
}

// Set(...) will set the attribute.
func (p Platform) Set(key, val string) {
	if strings.Contains(key, ",") || strings.Contains(val, ",") {
		panic("comma is not allowd in the platform attributes")
	}
	p.attributes.Set(key, val)
}

func (p Platform) OS() string {
	return p.attributes.Get("os")
}

func (p Platform) Arch() string {
	return p.attributes.Get("arch")
}

func (p Platform) String() string {
	attrs := p.attributes.Sorted()
	return strings.Join(attrs, ",")
}
