// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"fmt"
	"strings"
	"sync"
)

// Node represents a node (target file) in build graph.
type Node struct {
	mu sync.Mutex

	path   string
	inEdge EdgeID // the edge that generates the file for this node.
	outs   []EdgeID
}

func (n *Node) String() string { return n.path }

// Path is the path of the node.
func (n *Node) Path() string { return n.path }

// OutEdges returns out-edges of the node.
func (n *Node) OutEdges() []EdgeID {
	return n.outs
}

// InEdge returns in-edge of the node.
func (n *Node) InEdge() (EdgeID, bool) {
	e := n.inEdge
	return e, e != 0
}

// Edge represents an edge (action) in build graph.
// TODO(b/267409605): Add tests for Edge methods.
type Edge struct {
	edge  *edge
	state *State
}

type edge struct {
	mu sync.Mutex

	rule ruleID

	pool    poolID
	env     bindingID
	inputs  []NodeID
	outputs []NodeID

	// https://ninja-build.org/manual.html#ref_dependencies
	implicitDeps  int
	orderOnlyDeps int
	// https://ninja-build.org/manual.html#ref_outputs
	implicitOuts int
}

type edgeEnv struct {
	edge        *Edge
	shellEscape bool
	lookups     []string
	recursive   bool
}

func (ee *edgeEnv) Lookup(key string) string {
	e := ee.edge.edge
	sep := " "
	// Handle special in/out keys.
	// https://ninja-build.org/manual.html#ref_rule
	switch key {
	case "in_newline":
		sep = "\n"
		fallthrough
	case "in":
		n := len(e.inputs) - e.implicitDeps - e.orderOnlyDeps
		return ee.pathList(e.inputs[:n], sep)
	case "out":
		n := len(e.outputs) - e.implicitOuts
		return ee.pathList(e.outputs[:n], sep)
	}
	if ee.recursive {
		for _, s := range ee.lookups {
			if s == key {
				// TODO(b/271218091): better to return error property rather than panic,
				// as it doesn't recover on package boundary. It won't happen in chromium source,
				// so no need to fix it now, but better to fix it sometime.
				panic(fmt.Errorf("cycle in rule variables %q", ee.lookups))
			}
		}
	}
	rule := ee.edge.state.getRule(e.rule)
	val, ok := rule.Binding(key)
	if ok {
		ee.lookups = append(ee.lookups, key)
	}
	ee.recursive = true
	env := ee.edge.state.getBindingEnv(e.env)
	return env.lookupWithFallback(key, val, ee)
}

func (ee *edgeEnv) pathList(paths []NodeID, sep string) string {
	var s []string
	for _, n := range paths {
		node := ee.edge.state.Node(n)
		p := node.path
		if ee.shellEscape {
			p = shellEscape(p)
		}
		s = append(s, p)
	}
	return strings.Join(s, sep)
}

// Binding returns binding value in the edge.
func (e *Edge) Binding(name string) string {
	env := edgeEnv{edge: e, shellEscape: true}
	return env.Lookup(name)
}

// BindingBool returns true if binding is defined in the edge.
func (e *Edge) BindingBool(name string) bool {
	return e.Binding(name) != ""
}

// UnescapedBinding returns binding value without shell escape.
func (e *Edge) UnescapedBinding(name string) string {
	env := edgeEnv{edge: e, shellEscape: false}
	return env.Lookup(name)
}

// RawBinding returns raw eval string of binding value in the edge.
func (e *Edge) RawBinding(name string) string {
	env := edgeEnv{edge: e, shellEscape: true}
	sep := " "
	// Handle special in/out keys.
	// https://ninja-build.org/manual.html#ref_rule
	switch name {
	case "in_newline":
		sep = "\n"
		fallthrough
	case "in":
		n := len(e.edge.inputs) - e.edge.implicitDeps - e.edge.orderOnlyDeps
		return env.pathList(e.edge.inputs[:n], sep)
	case "out":
		n := len(e.edge.outputs) - e.edge.implicitOuts
		return env.pathList(e.edge.outputs[:n], sep)
	}
	rule := e.state.getRule(e.edge.rule)
	val, ok := rule.Binding(name)
	if !ok {
		return ""
	}
	return val.RawString()
}

// RuleName returns a rule name used by the edge.
func (e *Edge) RuleName() string {
	rule := e.state.getRule(e.edge.rule)
	return rule.Name()
}

// PoolName returns a pool name associated to the edge.
func (e *Edge) PoolName() string {
	pool := e.state.getPool(e.edge.pool)
	return pool.name
}

// Inputs returns input nodes of the edge.
func (e *Edge) Inputs() []NodeID {
	return e.edge.inputs
}

// Ins returns explicit input nodes (for $in) of the edge.
func (e *Edge) Ins() []NodeID {
	n := len(e.edge.inputs) - e.edge.implicitDeps - e.edge.orderOnlyDeps
	return e.edge.inputs[:n]
}

// TriggerInputs returns inputs nodes of the edge that would trigger
// the edge command. i.e. not including order_only inputs.
func (e *Edge) TriggerInputs() []NodeID {
	return e.edge.inputs[:len(e.edge.inputs)-e.edge.orderOnlyDeps]
}

// Outputs returns output nodes of the edge.
func (e *Edge) Outputs() []NodeID {
	return e.edge.outputs
}

// IsPhony returns true iff phony edge.
func (e *Edge) IsPhony() bool {
	return e.edge.rule == 0
}
