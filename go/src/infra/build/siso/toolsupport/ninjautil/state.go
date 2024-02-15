// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"fmt"
	"path/filepath"
	"strings"
)

// NodeID identifies a node (target file) in build graph.
type NodeID int

// EdgeID identifies an edge (action) in build graph.
type EdgeID int

type ruleID int
type bindingID int
type poolID int

const (
	rootBindingID bindingID = 0

	// nullEdgeID EdgeID = 0

	phonyRuleID ruleID = 0

	defaultPoolID poolID = 0
	consolePoolID poolID = 1
)

// A pool limits the number of concurrently running actions.
type pool struct {
	// Name identifies how this pool is referred to from rules or build statements.
	name string
	// Depth is the maximum number of actions allowed to run concurrently.
	depth int
}

// State contains all information in a scope about Ninja primitives relevant during execution time,
// such as pools, edges (= actions) and variable bindings.
type State struct {
	bindings []bindingEnv

	paths map[string]NodeID
	nodes []Node

	defaults []NodeID
	// phonies []NodeID

	edges []edge
	rules []rule

	pools []pool

	// Filenames parsed by the parser (e.g. build.ninja and its subninja etc.)
	filenames []string
}

// NewState creates new state.
func NewState() *State {
	return &State{
		bindings: []bindingEnv{
			{bindings: make(map[string]string)}, // root bindings
		},
		paths: make(map[string]NodeID),
		edges: []edge{
			{}, // 0 for no edge
		},
		rules: []rule{
			// The phony rule is used to "alias" targets to another name. We implement this as a "rule" that just takes
			// the specified targets as inputs, produces no outputs, runs no command.
			{name: "phony"},
		},
		pools: []pool{
			// The default pool is used when no other pool is specified. It has no limit on the number of concurrent actions.
			{name: "", depth: 0},
			// The console pool allows tasks access to stdin/stdout/stderr, thus is limited to one concurrent action.
			{name: "console", depth: 1},
		},
	}
}

func (s *State) getBindingEnv(env bindingID) *BindingEnv {
	return &BindingEnv{
		id:    env,
		state: s,
	}
}

func (s *State) lookupBindingEnv(env bindingID) bindingEnv {
	// TODO: load bindings from db, if not yet loaded.
	return s.bindings[env]
}

// LookupNode returns a node.
func (s *State) LookupNode(path string) (NodeID, bool) {
	n, ok := s.paths[path]
	return n, ok
}

func (s *State) Node(node NodeID) *Node {
	// TODO: load node from db if not yet loaded.
	return &s.nodes[node]
}

// DefaultNodes returns default nodes.
func (s *State) DefaultNodes() ([]NodeID, error) {
	// TODO: load from db if not yet loaded.
	return s.defaults, nil
}

// Targets returns target nodes for given args.
// If args is empty, returns default nodes.
// If arg has ^-suffix, it is treated as source of target.
// e.g. "foo.cc^" will be "foo.o", which is generated from foo.cc
func (s *State) Targets(args []string) ([]NodeID, error) {
	if len(args) == 0 {
		return s.DefaultNodes()
	}
	nodes := make([]NodeID, 0, len(args))
	for _, t := range args {
		t := filepath.ToSlash(t)
		var node NodeID
		if strings.HasSuffix(t, "^") {
			// Special syntax: "foo.cc^" means "the first output of foo.cc".
			t = strings.TrimSuffix(t, "^")
			nid, ok := s.LookupNode(t)
			if !ok {
				return nil, fmt.Errorf("unknown target %q", t)
			}
			n := s.Node(nid)
			outs := n.OutEdges()
			if len(outs) == 0 {
				// TODO(b/289309062): deps log first reverse deps node?
				return nil, fmt.Errorf("no outs for %q", t)
			}
			edge := s.Edge(outs[0])
			outputs := edge.Outputs()
			if len(outputs) == 0 {
				return nil, fmt.Errorf("out edge of %q has no output", t)
			}
			node = outputs[0]
		} else {
			nid, ok := s.LookupNode(t)
			if !ok {
				return nil, fmt.Errorf("unknown target %q", t)
			}
			node = nid
		}
		nodes = append(nodes, node)
	}
	return nodes, nil
}

// PhonyNodes returns phony's output nodes.
func (s *State) PhonyNodes() []NodeID {
	// TODO: compute phony nodes after parse and store in db.
	// TODO: move infer gn targets from ninjabuild to ninjautil?
	var phony []NodeID
	for _, e := range s.edges {
		if e.rule == phonyRuleID {
			phony = append(phony, e.outputs...)
		}
	}
	return phony
}

func (s *State) Edge(edge EdgeID) *Edge {
	// TODO: load edge from db if it is not yet loaded.
	e := &s.edges[edge]
	return &Edge{edge: e, state: s}
}

func (s *State) getRule(rule ruleID) *rule {
	// TODO: load edge from db if it is not yet loaded.
	return &s.rules[rule]
}

func (s *State) getPool(pool poolID) pool {
	// TODO: load pool from db if it is not yet loaded.
	return s.pools[pool]
}

// PoolDepths returns a map of pools
func (s *State) PoolDepths() map[string]int {
	// TODO: load pool from db if it is not yet loaded.
	m := make(map[string]int)
	for _, p := range s.pools {
		m[p.name] = p.depth
	}
	return m
}

// AddBinding adds bindings.
func (s *State) AddBinding(name, value string) {
	s.bindings[rootBindingID].bindings[name] = value
}

// Filenames returns files parsed by the parser (e.g. build.ninja and its subninja etc.)
func (s *State) Filenames() []string {
	return s.filenames
}
