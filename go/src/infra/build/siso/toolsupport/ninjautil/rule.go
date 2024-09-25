// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import "bytes"

// rule represents a build rule.
// Further reading: https://ninja-build.org/manual.html#_rules
// TODO(b/267409605): Add tests for Rule methods.
type rule struct {
	name     string
	bindings []binding[*evalString]
}

// Name returns rule's name.
func (r *rule) Name() string { return r.name }

// setVar adds bindings to the rule.
func (r *rule) setVar(key []byte, val *evalString) {
	r.bindings = append(r.bindings, binding[*evalString]{
		name:  key,
		value: val,
	})
}

func (r *rule) lookupVar(key []byte) *evalString {
	for _, b := range r.bindings {
		if bytes.Equal(b.name, key) {
			return b.value
		}
	}
	return nil
}
