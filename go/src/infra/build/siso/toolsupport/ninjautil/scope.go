// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"fmt"
	"io"
	"sort"
)

type scope struct {
	rules    map[string]*rule
	bindings map[string]*evalString
	parent   *scope
}

func (s *scope) lookupRule(ruleName []byte) (*rule, bool) {
	r, ok := s.rules[string(ruleName)]
	if ok {
		return r, true
	}
	if s.parent != nil {
		return s.parent.lookupRule(ruleName)
	}
	return nil, false
}

func (s *scope) setRule(rule *rule) {
	s.rules[rule.name] = rule
}

func (s *scope) lookupVar(name []byte) *evalString {
	v, ok := s.bindings[string(name)]
	if ok {
		return v
	}
	if s.parent != nil {
		return s.parent.lookupVar(name)
	}
	return nil
}

func (s *scope) setVar(name []byte, val *evalString) {
	s.bindings[string(name)] = val
}

func (s *scope) Print(w io.Writer) {
	var keys []string
	for k := range s.bindings {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(w, "%s = %s\n", key, s.bindings[key].v)
	}
}

type binding struct {
	name  []byte
	value *evalString
}

type bindingScope struct {
	scope    *scope
	bindings []binding
}

func (b *bindingScope) lookupVar(name []byte) *evalString {
	for _, v := range b.bindings {
		if bytes.Equal(v.name, name) {
			return v.value
		}
	}
	if b.scope == nil {
		return nil
	}
	return b.scope.bindings[string(name)]
}

func (b *bindingScope) setVar(name []byte, val *evalString) {
	b.bindings = append(b.bindings, binding{
		name:  name,
		value: val,
	})
}

func (b *bindingScope) lookupWithFallback(key []byte, v *evalString, env evalEnv) string {
	var buf bytes.Buffer
	for _, bv := range b.bindings {
		if bytes.Equal(bv.name, key) {
			return string(bv.value.evaluate(&buf))
		}
	}
	if v != nil {
		s, err := evaluate(env, &buf, v.v)
		if err != nil {
			return ""
		}
		return string(s)
	}
	if b.scope == nil {
		return ""
	}
	bv := b.scope.bindings[string(key)]
	if bv != nil {
		return string(bv.evaluate(&buf))
	}
	return ""
}

func (b *bindingScope) Print(w io.Writer) {
	if b.scope != nil {
		b.scope.Print(w)
		fmt.Println(w)
	}
	if len(b.bindings) == 0 {
		return
	}
	for _, bv := range b.bindings {
		fmt.Fprintf(w, " %s = %s\n", bv.name, bv.value.v)
	}
}
