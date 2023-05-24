// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"fmt"
	"runtime"
	"sort"
)

// Metadata contains structured metadata for the build.
type Metadata struct {
	// kv is an arbitrary key-value pair in the metadata.
	kv     map[string]string
	numCPU int
	goos   string
	goarch string
	// want to include hostname?
}

// NewMetadata returns an initialized Metadata struct.
func NewMetadata() Metadata {
	return Metadata{
		kv:     make(map[string]string),
		numCPU: runtime.NumCPU(),
		goos:   runtime.GOOS,
		goarch: runtime.GOARCH,
	}
}

// SortedKeys returns a sorted list of all available keys in the metadata.
func (md Metadata) SortedKeys() []string {
	keys := make([]string, 0, len(md.kv))
	for k := range md.kv {
		keys = append(keys, k)
	}
	// Include the well-known keys that are not set by calls to Set.
	keys = append(keys, "num_cpu", "goos", "goarch")
	// Sort keys for deterministic output.
	sort.Strings(keys)
	return keys
}

// Set sets a key-value pair in the metadata.
func (md Metadata) Set(key, value string) error {
	// Return an error if the caller tries to set a well-known key.
	switch key {
	case "num_cpu", "goos", "goarch":
		return fmt.Errorf("cannot override well-known key %q in metadata", key)
	}
	md.kv[key] = value
	return nil
}

// Get returns the value for the given key. If the key is not set, it returns
// the empty string.
func (md Metadata) Get(key string) string {
	// Handle the well-known keys that are not set by calls to Set.
	switch key {
	case "num_cpu":
		return fmt.Sprintf("%d", md.numCPU)
	case "goos":
		return md.goos
	case "goarch":
		return md.goarch
	}
	// Handle arbitrary keys set by calls to Set.
	return md.kv[key]
}

// AsSortedMap returns the metadata as a map. In addition to the key-value pairs set by
// calls to Set, it also includes the following keys:
//   - num_cpu: number of CPUs
//   - goos: the value of Go's GOOS constant
//   - goarch: the value of Go's GOARCH constant
func (md Metadata) AsSortedMap() map[string]string {
	m := make(map[string]string)
	keys := md.SortedKeys()
	for _, k := range keys {
		m[k] = md.Get(k)
	}
	return m
}
