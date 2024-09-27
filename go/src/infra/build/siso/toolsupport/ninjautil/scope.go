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
	"sync"
)

func newScope(parent *scope) *scope {
	return &scope{
		parent: parent,
	}
}

type bindingList struct {
	mu   sync.Mutex
	list []binding
}

type shardBindings struct {
	seed   maphash.Seed
	shards []bindingList
}

func newShardBindings(n int) *shardBindings {
	sb := &shardBindings{}
	sb.init(maphash.MakeSeed(), n)
	return sb
}

func (sb *shardBindings) init(seed maphash.Seed, n int) {
	sb.seed = seed
	for size := 1; ; size <<= 1 {
		if n/size < 8 {
			sb.shards = make([]bindingList, size)
			return
		}
	}
}

func (sb *shardBindings) get(key []byte) (evalString, bool) {
	var zero evalString
	if sb == nil {
		return zero, false
	}
	if len(sb.shards) == 0 {
		return zero, false
	}
	var m *bindingList
	if len(sb.shards) == 1 {
		m = &sb.shards[0]
	} else {
		h := maphash.Bytes(sb.seed, key)
		m = &sb.shards[h&uint64(len(sb.shards)-1)]
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.list {
		if bytes.Equal(key, m.list[i].name) {
			return m.list[i].value, true
		}
	}
	return zero, false
}

func (sb *shardBindings) set(key []byte, v evalString) {
	if sb == nil {
		return
	}
	if len(sb.shards) == 0 {
		return
	}
	var m *bindingList
	if len(sb.shards) == 1 {
		m = &sb.shards[0]
	} else {
		h := maphash.Bytes(sb.seed, key)
		m = &sb.shards[h&uint64(len(sb.shards)-1)]
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.list = append(m.list, binding{
		name:  key,
		value: v,
	})
}

func (sb *shardBindings) keys() []string {
	if sb == nil {
		return nil
	}
	var keys []string
	for i := range sb.shards {
		m := &sb.shards[i]
		m.mu.Lock()
		for _, b := range m.list {
			keys = append(keys, string(b.name))
		}
		m.mu.Unlock()
	}
	return keys
}

type scope struct {
	rules    *ruleMap
	bindings *shardBindings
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

func (s *scope) setRule(rule *rule) error {
	return s.rules.setRule(rule)
}

func (s *scope) lookupVar(name []byte) (evalString, bool) {
	v, ok := s.bindings.get(name)
	if ok {
		return v, ok
	}
	if s.parent != nil {
		return s.parent.lookupVar(name)
	}
	return evalString{}, false
}

func (s *scope) setVar(name []byte, val evalString) {
	s.bindings.set(name, val)
}

func (s *scope) Print(w io.Writer) {
	if s == nil {
		return
	}
	if s.parent != nil {
		s.parent.Print(w)
	}
	keys := s.bindings.keys()
	if len(keys) == 0 {
		return
	}
	sort.Strings(keys)
	for _, key := range keys {
		ev, _ := s.bindings.get([]byte(key))
		fmt.Fprintf(w, "%s = %s\n", key, ev.v)
	}
	fmt.Fprintln(w)
}

type binding struct {
	name  []byte
	value evalString
}

type bindingScope struct {
	scope      *scope
	buf        []byte
	statements []statement
}

func (b *bindingScope) lookupVarLocal(name []byte) (evalString, bool) {
	for i := len(b.statements) - 1; i >= 0; i-- {
		st := b.statements[i]
		key := bytes.TrimSpace(b.buf[st.s:st.v])
		if !bytes.Equal(key, name) {
			continue
		}
		v := b.buf[st.v+1 : st.e]
		v = bytes.TrimSpace(v)
		return evalString{
			v:   v,
			esc: bytes.Count(v, []byte{'$'}),
		}, true
	}
	return evalString{}, false
}

func (b *bindingScope) lookupVar(name []byte) (evalString, bool) {
	ev, ok := b.lookupVarLocal(name)
	if ok {
		return ev, true
	}
	if b.scope == nil {
		return evalString{}, false
	}
	return b.scope.lookupVar(name)
}

func (b *bindingScope) set(buf []byte, statements []statement) {
	b.buf = buf
	b.statements = statements
}

func (b *bindingScope) lookupWithFallback(key []byte, v *evalString, env evalEnv) string {
	var buf bytes.Buffer
	ev, ok := b.lookupVarLocal(key)
	if ok {
		s, err := evaluate(env, &buf, ev)
		if err != nil {
			return ""
		}
		return string(s)
	}
	if v != nil {
		s, err := evaluate(env, &buf, *v)
		if err != nil {
			return ""
		}
		return string(s)
	}
	if b.scope == nil {
		return ""
	}
	value, ok := b.scope.lookupVar(key)
	if ok {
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
	if len(b.statements) == 0 {
		return
	}
	for _, st := range b.statements {
		fmt.Fprintf(w, "%s", b.buf[st.s:st.e])
	}
}
