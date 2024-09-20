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
	bindings []binding
}

// Name returns rule's name.
func (r *rule) Name() string { return r.name }

// setVar adds bindings to the rule.
func (r *rule) setVar(key []byte, val *bindingVar) {
	r.bindings = append(r.bindings, binding{
		name:  key,
		value: val,
	})
}

func (r *rule) lookupVar(key []byte) *bindingVar {
	for _, b := range r.bindings {
		if bytes.Equal(b.name, key) {
			return b.value
		}
	}
	return nil
}

// ruleBinding is a mappings of rule names to rules.
type ruleBinding struct {
	rules  map[string]*rule
	parent *ruleBinding
}

func newRuleBinding(parent *ruleBinding) *ruleBinding {
	return &ruleBinding{
		rules:  make(map[string]*rule),
		parent: parent,
	}
}

func (b *ruleBinding) addRule(rule *rule) {
	b.rules[rule.Name()] = rule
}

// lookupRule looks up rules in the binding env.
func (b *ruleBinding) lookupRule(ruleName []byte) (*rule, bool) {
	r, ok := b.rules[string(ruleName)]
	if ok {
		return r, true
	}
	if b.parent != nil {
		return b.parent.lookupRule(ruleName)
	}
	return nil, false
}

// lookupRuleCurrentScope looks up rules in the current scope in the binding env.
func (b *ruleBinding) lookupRuleCurrentScope(ruleName string) (*rule, bool) {
	r, ok := b.rules[ruleName]
	return r, ok
}
