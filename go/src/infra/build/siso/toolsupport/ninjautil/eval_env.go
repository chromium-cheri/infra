// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"fmt"
	"io"
	"sort"
	"sync"
)

// Env implementations provide a scope for looking up bindings.
// Bindings are more commonly known as variables for Ninja users.
// Further reading: https://ninja-build.org/manual.html#_variables
type Env interface {
	// Look up the binding in the environment.
	Lookup(string) string
	lookup([]byte) string
}

// EvalString represents a sequence of Ninja literals or variables which can be
// evaluated in an Env.
// TODO(b/267409605): Add tests for EvalString methods.
type EvalString struct {
	s       []byte
	literal bool
}

// Evaluate evaluates the eval string in the env.
func (e EvalString) Evaluate(env Env) []byte {
	var buf bytes.Buffer
	return e.evaluate(&buf, env)
}

func (e EvalString) evaluate(buf *bytes.Buffer, env Env) []byte {
	if e.literal {
		return e.s
	}
	var pos int
	buf.Reset()
	nonLiterals := nonLiteralChar
loop:
	// TODO(b/267409605): Add test coverage for path=true.
	for {
		cur := e.s[pos:]
		if len(cur) == 0 {
			break
		}
		if i := matchLiteral(nonLiterals, cur); i > 0 {
			buf.Write(cur[:i])
			pos += i
			continue
		}
		if bytes.HasPrefix(cur, []byte("\r\n")) {
			break loop
		}
		if cur[0] == '\n' {
			break loop
		}
		// TODO(b/267409605): Ensure all cases have test coverage.
		switch cur[0] {
		case ' ', ':', '|':
			buf.Write(cur[:1])
			pos++
			continue
		}
		if bytes.HasPrefix(cur, []byte("$$")) {
			buf.Write(cur[1:2])
			pos += 2
			continue
		}
		if bytes.HasPrefix(cur, []byte("$ ")) {
			buf.Write(cur[1:2])
			pos += 2
			continue
		}
		if bytes.HasPrefix(cur, []byte("$\r\n")) {
			pos += 3
			for pos < len(e.s) && e.s[pos] == ' ' {
				pos++
			}
			continue
		}
		if bytes.HasPrefix(cur, []byte("$\n")) {
			pos += 2
			for pos < len(e.s) && e.s[pos] == ' ' {
				pos++
			}
			continue
		}
		if bytes.HasPrefix(cur, []byte("$:")) {
			buf.Write(cur[1:2])
			pos += 2
			continue
		}
		if i, simple, ok := matchVarref(cur); ok {
			var varname []byte
			if simple {
				varname = cur[1:1]
			} else {
				varname = cur[2 : i-1]
			}
			buf.WriteString(env.lookup(varname))
			pos += i
			continue
		}
		break
	}
	return buf.Bytes()
}

// RawString returns a raw string of eval string.
func (e EvalString) RawString() string {
	return string(e.s)
}

func parseEvalString(in string) (EvalString, error) {
	l := lexer{buf: []byte(in + "\n")}
	estr, err := l.VarValue()
	return estr, err
}

func (e EvalString) empty() bool {
	return len(e.s) == 0
}

// String returns parsed eval string.
func (e EvalString) String() string {
	return string(e.s)
}

// rule represents a build rule.
// Further reading: https://ninja-build.org/manual.html#_rules
// TODO(b/267409605): Add tests for Rule methods.
type rule struct {
	name     string
	bindings map[string]EvalString
}

func newRule(name string) *rule {
	return &rule{
		name:     name,
		bindings: make(map[string]EvalString),
	}
}

// Name returns rule's name.
func (r *rule) Name() string { return r.name }

// addBinding adds bindings to the rule.
func (r *rule) addBinding(key string, val EvalString) {
	r.bindings[key] = val
}

// Binding returns binding in the rule.
func (r *rule) Binding(key string) (EvalString, bool) {
	v, ok := r.bindings[key]
	return v, ok
}

func (r *rule) hasBinding(key string) bool {
	_, ok := r.bindings[key]
	return ok
}

type bindingValue struct {
	mu sync.Mutex
	e  EvalString
	s  string
	ok bool
}

// BindingEnv is an implementation of the Env interface which holds mappings of
// binding names to values, and a pointer to a parent BindingEnv.
// TODO(b/267409605): Add tests for BindingEnv methods.
type BindingEnv struct {
	mu       sync.Mutex
	bindings map[string]*bindingValue

	parent *BindingEnv
}

func newBindingEnv(parent *BindingEnv) *BindingEnv {
	return &BindingEnv{
		bindings: make(map[string]*bindingValue),
		parent:   parent,
	}
}

func (b *BindingEnv) lookupBinding(key []byte) (string, bool) {
	v, ok := b.bindings[string(key)]
	if ok {
		v.mu.Lock()
		defer v.mu.Unlock()
		if v.ok {
			return v.s, true
		}
		v.s = string(v.e.Evaluate(b))
		v.ok = true
		return v.s, true
	}
	return "", false
}

// Lookup looks up key in the binding env.
func (b *BindingEnv) Lookup(key string) string {
	return b.lookup([]byte(key))
}

func (b *BindingEnv) lookup(key []byte) string {
	s, ok := b.lookupBinding(key)
	if ok {
		return s
	}
	if b.parent != nil {
		return b.parent.lookup(key)
	}
	return ""
}

// addBinding adds binding to the binding env.
func (b *BindingEnv) addBinding(key string, val EvalString) {
	b.bindings[key] = &bindingValue{e: val}
}

// lookupWithFallback looks up binding env and fallback to v in env if not found.
func (b *BindingEnv) lookupWithFallback(key string, v EvalString, env Env) string {
	val, ok := b.lookupBinding([]byte(key))
	if ok {
		return val
	}
	if !v.empty() {
		return string(v.Evaluate(env))
	}
	if b.parent != nil {
		return b.parent.Lookup(key)
	}
	return ""
}

// Print writes binding env in writer.
func (b *BindingEnv) Print(w io.Writer) {
	if b.parent != nil {
		b.parent.Print(w)
		fmt.Fprintln(w)
	}
	if len(b.bindings) == 0 {
		return
	}
	var keys []string
	for k := range b.bindings {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v, _ := b.lookupBinding([]byte(k))
		fmt.Fprintf(w, "%s = %s\n", escapeNinjaToken(k), escapeNinjaValue(v))
	}
	fmt.Fprintln(w)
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
func (b *ruleBinding) lookupRule(ruleName string) (*rule, bool) {
	r, ok := b.rules[ruleName]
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
