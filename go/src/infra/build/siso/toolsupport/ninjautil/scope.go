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

type shardBindings[T any] struct {
	seed   maphash.Seed
	shards [][]binding[T]
}

func newShardBindings[T any](n int) *shardBindings[T] {
	sb := &shardBindings[T]{}
	sb.init(maphash.MakeSeed(), n)
	return sb
}

func (sb *shardBindings[T]) init(seed maphash.Seed, n int) {
	sb.seed = seed
	for size := 1; ; size <<= 1 {
		if n/size < 8 {
			sb.shards = make([][]binding[T], size)
			return
		}
	}
}

func (sb *shardBindings[T]) get(key []byte) (T, bool) {
	var zero T
	if sb == nil {
		return zero, false
	}
	if len(sb.shards) == 0 {
		return zero, false
	}
	var m []binding[T]
	if len(sb.shards) == 1 {
		m = sb.shards[0]
	} else {
		h := maphash.Bytes(sb.seed, key)
		m = sb.shards[h&uint64(len(sb.shards)-1)]
	}
	for i := range m {
		if bytes.Equal(key, m[i].name) {
			return m[i].value, true
		}
	}
	return zero, false
}

func (sb *shardBindings[T]) set(key []byte, v T) {
	if sb == nil {
		return
	}
	if len(sb.shards) == 0 {
		return
	}
	var m *[]binding[T]
	if len(sb.shards) == 1 {
		m = &sb.shards[0]
	} else {
		h := maphash.Bytes(sb.seed, key)
		m = &sb.shards[h&uint64(len(sb.shards)-1)]
	}
	*m = append(*m, binding[T]{
		name:  key,
		value: v,
	})
}

func (sb *shardBindings[T]) keys() []string {
	var keys []string
	for _, m := range sb.shards {
		for _, b := range m {
			keys = append(keys, string(b.name))
		}
	}
	return keys
}

type scope struct {
	rules    *ruleMap
	bindings *shardBindings[*evalString]
	parent   *scope
}

func (s *scope) lookupRule(ruleName []byte) (*rule, bool) {
	r, ok := s.rules.lookupRule(ruleName)
	if ok {
		return r, true
	}
	if s.parent != nil {
		return s.parent.lookupRule(ruleName)
	}
	return nil, false
}

func (s *scope) setRule(rule *rule) {
	s.rules.setRule(rule)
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

type binding[T any] struct {
	name  []byte
	value T
}

type bindingScope struct {
	scope      *scope
	buf        []byte
	statements []statement
}

func (b *bindingScope) lookupVarLocal(name []byte) *evalString {
	for i := len(b.statements) - 1; i >= 0; i-- {
		st := b.statements[i]
		key := bytes.TrimSpace(b.buf[st.s:st.v])
		if !bytes.Equal(key, name) {
			continue
		}
		v := b.buf[st.v+1 : st.e]
		v = bytes.TrimSpace(v)
		return &evalString{
			v:   v,
			esc: bytes.Count(v, []byte{'$'}),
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
		s, err := evaluate(env, &buf, ev)
		if err != nil {
			return ""
		}
		return string(s)
	}
	if v != nil {
		s, err := evaluate(env, &buf, v)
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
		s, err := evaluate(env, &buf, value)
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
