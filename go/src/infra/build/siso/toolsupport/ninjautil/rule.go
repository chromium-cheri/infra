// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"fmt"
	"hash/maphash"
	"sync/atomic"
)

// rule represents a build rule.
// Further reading: https://ninja-build.org/manual.html#_rules
// TODO(b/267409605): Add tests for Rule methods.
type rule struct {
	next     *rule // for ruleMap
	name     string
	bindings []binding
}

// Name returns rule's name.
func (r *rule) Name() string { return r.name }

// setVar adds bindings to the rule.
func (r *rule) setVar(key []byte, val evalString) {
	r.bindings = append(r.bindings, binding{
		name:  key,
		value: val,
	})
}

func (r *rule) lookupVar(key []byte) (evalString, bool) {
	for _, b := range r.bindings {
		if bytes.Equal(b.name, key) {
			return b.value, true
		}
	}
	return evalString{}, false
}

const ruleMapArraySize = 1 << 20

type ruleMap struct {
	seed  maphash.Seed
	rules [ruleMapArraySize]atomic.Pointer[rule]
}

func newRuleMap() *ruleMap {
	return &ruleMap{
		seed: maphash.MakeSeed(),
	}
}

func (rm *ruleMap) setRule(r *rule) error {
	if rm == nil {
		return fmt.Errorf("unable to set rule %q", r.name)
	}
	h := maphash.String(rm.seed, r.name)
	slot := &rm.rules[h&(ruleMapArraySize-1)]
	var newHead *rule
	var search *rule
	for {
		head := slot.Load()
		search = head
		for search != nil {
			if search.name == r.name {
				return fmt.Errorf("duplicate rule %q", r.name)
			}
			search = search.next
		}
		newHead = r
		r.next = head
		if slot.CompareAndSwap(head, newHead) {
			return nil
		}
	}
}

func (rm *ruleMap) lookupRule(name []byte) (*rule, bool) {
	if rm == nil {
		return nil, false
	}
	h := maphash.Bytes(rm.seed, name)
	r := rm.rules[h&(ruleMapArraySize-1)].Load()
	for r != nil {
		if bytes.Equal([]byte(r.name), name) {
			return r, true
		}
		r = r.next
	}
	return nil, false
}
