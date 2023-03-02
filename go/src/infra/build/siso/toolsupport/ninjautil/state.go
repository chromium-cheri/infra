// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import "fmt"

var (
	// Default pool has infinite depth.
	// https://ninja-build.org/manual.html#ref_pool:~:text=the%20default%0A%23%20pool%2C%20which%20has%20infinite%20depth
	defaultPool = newPool("", 0)
	// Console pool allows tasks access to stdin/stdout/stderr.
	// https://ninja-build.org/manual.html#_the_literal_console_literal_pool
	consolePool = newPool("console", 1)
	// The special phony rule allows aliasing for other targets.
	// https://ninja-build.org/manual.html#_the_literal_phony_literal_rule
	phonyRule = newRule("phony")
)

// Pool is a ninja pool.
// https://ninja-build.org/manual.html#ref_pool
type Pool struct {
	name  string
	depth int
}

func newPool(name string, depth int) *Pool {
	return &Pool{name: name, depth: depth}
}

// State is manifest state.
type State struct {
	pools    map[string]*Pool
	paths    map[string]*Node
	edges    []*Edge
	bindings *BindingEnv
	defaults []*Node

	filenames []string
}

// NewState creates new state.
func NewState() *State {
	bindings := newBindingEnv(nil)
	bindings.addRule(phonyRule)
	return &State{
		pools: map[string]*Pool{
			"":        defaultPool,
			"console": consolePool,
		},
		paths:    make(map[string]*Node, 65536),
		bindings: bindings,
	}
}

func (s *State) addPool(pool *Pool) {
	s.pools[pool.name] = pool
}

// LookupPool looks up pool.
func (s *State) LookupPool(poolName string) (*Pool, bool) {
	p, ok := s.pools[poolName]
	return p, ok
}

func (s *State) addEdge(rule *Rule) *Edge {
	edge := &Edge{
		rule: rule,
		pool: defaultPool,
		env:  s.bindings,
	}
	s.edges = append(s.edges, edge)
	return edge
}

// Node returns a node.
func (s *State) Node(path []byte) *Node {
	n, ok := s.paths[string(path)]
	if ok {
		return n
	}
	pathStr := string(path)
	n = &Node{path: pathStr}
	s.paths[pathStr] = n
	return n
}

// NumNodes returns a number of nodes.
func (s *State) NumNodes() int {
	return len(s.paths)
}

// LookupNode returns a node.
func (s *State) LookupNode(path string) (*Node, bool) {
	n, ok := s.paths[path]
	return n, ok
}

func (s *State) addIn(edge *Edge, path []byte) {
	n := s.Node(path)
	edge.inputs = append(edge.inputs, n)
	n.addOutEdge(edge)
}

func (s *State) addOut(edge *Edge, path []byte) bool {
	// Nodes can only have one incoming edge
	n := s.Node(path)
	if n.hasInEdge() {
		return false
	}
	edge.outputs = append(edge.outputs, n)
	n.inEdge = edge
	return true
}

func (s *State) addDefault(path string) error {
	n, ok := s.LookupNode(path)
	if !ok {
		return fmt.Errorf("unknown target %q", path)
	}
	s.defaults = append(s.defaults, n)
	return nil
}

// RootNodes returns root nodes, that are nodes without outputs.
func (s *State) RootNodes() ([]*Node, error) {
	var roots []*Node
	for _, e := range s.edges {
		for _, out := range e.outputs {
			if len(out.outs) == 0 {
				roots = append(roots, out)
			}
		}
	}
	if len(s.edges) != 0 && len(roots) == 0 {
		return nil, fmt.Errorf("could not determine root nodes of build graph")
	}
	return roots, nil
}

// DefaultNodes returns default nodes.
func (s *State) DefaultNodes() ([]*Node, error) {
	ns := s.defaults
	if len(ns) > 0 {
		return ns, nil
	}
	return s.RootNodes()
}

// AddBinding adds bindings.
func (s *State) AddBinding(name, value string) {
	s.bindings.AddBinding(name, value)
}

// Lookup looks up binding.
func (s *State) LookupBinding(name string) string {
	return s.bindings.Lookup(name)
}

// Filenames returns filenames of the manifest.
func (s *State) Filenames() []string {
	return s.filenames
}
