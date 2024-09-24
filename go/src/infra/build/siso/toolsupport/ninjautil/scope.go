// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"fmt"
	"hash/maphash"
	"io"
	"sort"
)

func newScope(parent *scope) *scope {
	return &scope{
		parent: parent,
	}
}

type shardBindings struct {
	seed   maphash.Seed
	shards [][]binding
}

func newShardBindings(n int) *shardBindings {
	sb := &shardBindings{
		seed: maphash.MakeSeed(),
	}
	for size := 1; ; size <<= 1 {
		if n/size < 1024 {
			sb.shards = make([][]binding, size)
			return sb
		}
	}
}

func (sb *shardBindings) get(key []byte) (*evalString, bool) {
	if sb == nil {
		return nil, false
	}
	h := maphash.Bytes(sb.seed, key)
	m := sb.shards[h&uint64(len(sb.shards)-1)]
	for _, b := range m {
		if bytes.Equal(key, b.name) {
			return b.value, true
		}
	}
	return nil, false
}

func (sb *shardBindings) set(key []byte, v *evalString) {
	if sb == nil {
		return
	}
	h := maphash.Bytes(sb.seed, key)
	m := &sb.shards[h&uint64(len(sb.shards)-1)]
	*m = append(*m, binding{
		name:  key,
		value: v,
	})
}

func (sb *shardBindings) keys() []string {
	var keys []string
	for _, m := range sb.shards {
		for _, b := range m {
			keys = append(keys, string(b.name))
		}
	}
	return keys
}

type scope struct {
	rules    map[string]*rule
	bindings *shardBindings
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
	v, ok := s.bindings.get(name)
	if ok {
		return v
	}
	if s.parent != nil {
		return s.parent.lookupVar(name)
	}
	return nil
}

func (s *scope) setVar(name []byte, val *evalString) {
	s.bindings.set(name, val)
}

func (s *scope) Print(w io.Writer) {
	keys := s.bindings.keys()
	sort.Strings(keys)
	for _, key := range keys {
		ev, _ := s.bindings.get([]byte(key))
		fmt.Fprintf(w, "%s = %s\n", key, ev.v)
	}
}

type binding struct {
	name  []byte
	value *evalString
}

type bindingScope struct {
	scope      *scope
	buf        []byte
	statements []statement
}

func (b *bindingScope) lookupVarLocal(name []byte) *evalString {
	for _, st := range b.statements {
		key := bytes.TrimSpace(b.buf[st.s:st.v])
		if !bytes.Equal(key, name) {
			continue
		}
		v := b.buf[st.v+1 : st.e]
		v = bytes.TrimSpace(v)
		return &evalString{
			v: v,
		}
	}
	return nil
}

func (b *bindingScope) lookupVar(name []byte) *evalString {
	ev := b.lookupVarLocal(name)
	if ev != nil {
		return ev
	}
	if b.scope == nil {
		return nil
	}
	return b.scope.lookupVar(name)
}

func (b *bindingScope) set(buf []byte, statements []statement) {
	b.buf = buf
	b.statements = statements
}

func (b *bindingScope) lookupWithFallback(key []byte, v *evalString, env evalEnv) string {
	var buf bytes.Buffer
	ev := b.lookupVarLocal(key)
	if ev != nil {
		if ev.varrefs != nil {
			return string(ev.evaluate(&buf))
		}
		s, err := evaluate(env, &buf, ev.v)
		if err != nil {
			return ""
		}
		return string(s)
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
	value := b.scope.lookupVar(key)
	if value != nil {
		if value.varrefs != nil {
			return string(value.evaluate(&buf))
		}
		s, err := evaluate(env, &buf, value.v)
		if err != nil {
			return ""
		}
		return string(s)
	}
	return ""
}

func (b *bindingScope) Print(w io.Writer) {
	if b.scope != nil {
		b.scope.Print(w)
		fmt.Println(w)
	}
	// TODO
	/*
		if len(b.bindings) == 0 {
			return
		}
		for _, bv := range b.bindings {
			fmt.Fprintf(w, " %s = %s\n", bv.name, bv.value.v)
		}
	*/
}
