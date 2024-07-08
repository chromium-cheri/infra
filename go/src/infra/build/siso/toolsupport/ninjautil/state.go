// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	log "github.com/golang/glog"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/scandeps"
	pb "infra/build/siso/toolsupport/ninjautil/proto"
)

var (
	// The default pool is used when no other pool is specified. It has no limit on the number of concurrent actions.
	defaultPool = newPool("", 0)
	// The console pool allows tasks access to stdin/stdout/stderr, thus is limited to one concurrent action.
	consolePool = newPool("console", 1)
	// The phony rule is used to "alias" targets to another name. We implement this as a "rule" that just takes
	// the specified targets as inputs, produces no outputs, runs no command.
	phonyRule = newRule("phony")
)

// A Pool limits the number of concurrently running actions.
type Pool struct {
	// Name identifies how this pool is referred to from rules or build statements.
	name string
	// Depth is the maximum number of actions allowed to run concurrently.
	depth int
}

// Name returns the pool name.
func (p *Pool) Name() string {
	return p.name
}

// Depth returns the depth of the pool.
func (p *Pool) Depth() int {
	return p.depth
}

func newPool(name string, depth int) *Pool {
	return &Pool{name: name, depth: depth}
}

// State contains all information in a scope about Ninja primitives relevant during execution time,
// such as pools, edges (= actions) and variable bindings.
type State struct {
	// Pools map from pool name to *Pool.
	pools sync.Map // string:poolName -> *Pool

	// Paths map from target name (or pathname used in build's inputs/outputs) to *Node.
	paths    sync.Map // map[string]*Node
	numPaths atomic.Int64

	// Bindings contains all rules and variables defined in this scope.
	bindings *BindingEnv

	mu sync.Mutex // protects edges, defaults, filenames

	// Edges is a list of all actions defined in the Ninja file.
	edges []*Edge
	// Defaults is a list of default targets, i.e. those built if the user does not specify targets to build.
	defaults []*Node
	// Filenames parsed by the parser (e.g. build.ninja and its subninja etc.)
	filenames []string
}

// NewState creates new state.
func NewState() *State {
	bindings := newBindingEnv(nil)
	s := &State{
		bindings: bindings,
	}
	s.pools.Store("", defaultPool)
	s.pools.Store("console", consolePool)
	return s
}

func (s *State) addPool(pool *Pool) {
	s.pools.Store(pool.name, pool)
}

// LookupPool looks up pool.
func (s *State) LookupPool(poolName string) (*Pool, bool) {
	p, ok := s.pools.Load(poolName)
	if !ok {
		return nil, false
	}
	return p.(*Pool), ok
}

// Pools returns a map of pools
func (s *State) Pools() map[string]*Pool {
	m := make(map[string]*Pool)
	s.pools.Range(func(key, value any) bool {
		poolName := key.(string)
		pool := value.(*Pool)
		m[poolName] = pool
		return true
	})
	return m
}

// node returns a node.
func (s *State) node(path []byte) *Node {
	nv, loaded := s.paths.LoadOrStore(string(path), &Node{})
	if loaded {
		return nv.(*Node)
	}
	s.numPaths.Add(1)
	pathStr := string(path)
	n := nv.(*Node)
	n.path = pathStr
	return n
}

// NumNodes returns a number of nodes.
func (s *State) NumNodes() int {
	return int(s.numPaths.Load())
}

// LookupNode returns a node.
func (s *State) LookupNode(path string) (*Node, bool) {
	nv, ok := s.paths.Load(path)
	if ok {
		return nv.(*Node), true
	}
	return nil, false
}

func (s *State) addIn(edge *Edge, path []byte) {
	n := s.node(path)
	edge.inputs = append(edge.inputs, n)
	n.mu.Lock()
	defer n.mu.Unlock()
	n.addOutEdge(edge)
}

func (s *State) addOut(edge *Edge, path []byte) bool {
	// Nodes can only have one incoming edge
	n := s.node(path)
	n.mu.Lock()
	if n.hasInEdge() {
		n.mu.Unlock()
		return false
	}
	n.inEdge = edge
	n.mu.Unlock()
	edge.outputs = append(edge.outputs, n)
	return true
}

// RootNodes returns root nodes, that are nodes without output actions.
// (Hence can be considered final artifacts, i.e. other nodes will not use root nodes as inputs.)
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

// Targets returns target nodes for given args.
// If args is empty, returns default nodes.
// If arg has ^-suffix, it is treated as source of target.
// e.g. "foo.cc^" will be "foo.o", which is generated from foo.cc
func (s *State) Targets(args []string) ([]*Node, error) {
	if len(args) == 0 {
		return s.DefaultNodes()
	}
	nodes := make([]*Node, 0, len(args))
	for _, t := range args {
		t := filepath.ToSlash(t)
		var node *Node
		if strings.HasSuffix(t, "^") {
			n, ok := s.hatTarget(t)
			if !ok {
				return nil, fmt.Errorf("unknown target %q", t)
			}
			outs := n.OutEdges()
			if len(outs) == 0 {
				// TODO(b/289309062): deps log first reverse deps node?
				return nil, fmt.Errorf("no outs for %q", t)
			}
			edge := outs[0]
			outputs := edge.Outputs()
			if len(outputs) == 0 {
				return nil, fmt.Errorf("out edge of %q has no output", t)
			}
			node = outputs[0]
		} else {
			n, ok := s.LookupNode(t)
			if !ok {
				return nil, fmt.Errorf("unknown target %q", t)
			}
			node = n
		}
		nodes = append(nodes, node)
	}
	return nodes, nil
}

// Special syntax: "foo.cc^" means "the first output of foo.cc".
// for header file, try to find one of the source file which has
// a direct #include for the header.
// i.e. "foo.h^" will be equivalent with "foo.cc^"
// TODO(b/336185923): document this.
func (s *State) hatTarget(t string) (*Node, bool) {
	ctx := context.Background() // TODO: take from caller.
	t = strings.TrimSuffix(t, "^")
	n, ok := s.LookupNode(t)
	if ok {
		return n, true
	}
	switch filepath.Ext(t) {
	case ".h", ".hxx", ".hpp", ".inc":
	default:
		return nil, false
	}
	// special handling for header file.
	incname := filepath.Base(t)
	dirname := filepath.Dir(t)
	// check the file include the header file.
	// TODO: use hashfs here?
	dirents, err := os.ReadDir(dirname)
	if err != nil {
		return nil, false
	}
	files := make(map[string]bool)
	for _, dirent := range dirents {
		files[dirent.Name()] = true
	}
	tbase := strings.TrimSuffix(t, filepath.Ext(t))

	checkNode := func(fname string) (*Node, bool) {
		buf, err := os.ReadFile(fname)
		if err != nil {
			return nil, false
		}
		includes, _, err := scandeps.CPPScan(ctx, fname, buf)
		if err != nil {
			return nil, false
		}
		for _, inc := range includes {
			// inc should be `"foo.h"` or `<foo.h>`
			switch inc[len(inc)-1] {
			case '"', '>':
				inc = inc[1 : len(inc)-1]
			default:
				continue
			}
			if filepath.Base(inc) == incname {
				n, ok := s.LookupNode(fname)
				if ok {
					return n, true
				}
			}
		}
		return nil, false
	}
	// prefer same stem, test or unittest.
	sourceExts := []string{".cc", "_test.cc", "_unittest.cc", ".c", ".cxx", ".cpp", ".m", ".mm", ".S"}
	for _, ext := range sourceExts {
		tt := tbase + ext
		delete(files, filepath.Base(tt))
		n, ok := checkNode(tt)
		if ok {
			return n, true
		}
	}
	var filenames []string
	for fname := range files {
		filenames = append(filenames, fname)
	}
	sort.Strings(filenames)
	for _, fname := range filenames {
		n, ok := checkNode(filepath.ToSlash(filepath.Join(dirname, fname)))
		if ok {
			return n, true
		}
	}
	return nil, false
}

func (s *State) mergeFileState(fstate *fileState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.edges = append(s.edges, fstate.edges...)
	s.defaults = append(s.defaults, fstate.defaults...)
	s.filenames = append(s.filenames, fstate.filenames...)
}

// PhonyNodes returns phony's output nodes.
func (s *State) PhonyNodes() []*Node {
	var phony []*Node
	for _, e := range s.edges {
		if e.IsPhony() {
			phony = append(phony, e.Outputs()...)
		}
	}
	return phony
}

// AddBinding adds bindings.
func (s *State) AddBinding(name, value string) {
	s.bindings.addBinding(name, value)
}

// LookupBinding looks up binding.
func (s *State) LookupBinding(name string) string {
	return s.bindings.Lookup(name)
}

// Filenames returns files parsed by the parser (e.g. build.ninja and its subninja etc.)
func (s *State) Filenames() []string {
	return s.filenames
}

func (s *State) toProto(ctx context.Context) *pb.State {
	started := time.Now()
	defer func() {
		clog.Infof(ctx, "ninja state to proto %s", time.Since(started))
	}()

	var names []string
	s.pools.Range(func(k, _ any) bool {
		key := k.(string)
		switch key {
		case "", "console":
			return true
		}
		names = append(names, key)
		return true
	})
	sort.Strings(names)
	pools := []*pb.Pool{
		{Name: ""},
		{Name: "console", Depth: 1},
	}
	poolsIndex := make(map[string]int32)
	poolsIndex[""] = 0
	poolsIndex["console"] = 1
	for _, name := range names {
		pool, _ := s.LookupPool(name)
		poolsIndex[name] = int32(len(pools))
		pools = append(pools, &pb.Pool{
			Name:  name,
			Depth: int32(pool.depth),
		})
	}
	names = names[:0]
	s.paths.Range(func(k, _ any) bool {
		key := k.(string)
		names = append(names, key)
		return true
	})
	sort.Strings(names)
	var targets []*pb.Target
	nodesIndex := make(map[*Node]int32, s.numPaths.Load())
	for i, name := range names {
		node, _ := s.LookupNode(name)
		nodesIndex[node] = int32(i)
		targets = append(targets, &pb.Target{
			Pathname: name,
			NumOuts:  int32(len(node.outs)),
		})
	}

	defaults := make([]int32, 0, len(s.defaults))
	for _, node := range s.defaults {
		i, ok := nodesIndex[node]
		if !ok {
			log.Fatalf("unknown default node %v", node)
		}
		defaults = append(defaults, i)
	}

	bindingsIndex := make(map[*BindingEnv]int32)
	rulesIndex := make(map[*rule]int32)
	m := &pb.State{
		Pools:     pools,
		Targets:   targets,
		Defaults:  defaults,
		Filenames: s.filenames,
	}
	ruleToProto(phonyRule, rulesIndex, m)
	bindingToProto(s.bindings, bindingsIndex, m)

	for _, edge := range s.edges {
		ruleIdx := ruleToProto(edge.rule, rulesIndex, m)
		poolIdx, ok := poolsIndex[edge.pool.name]
		if !ok {
			log.Fatalf("unknown pool %q", edge.pool.name)
		}
		bindingIdx := bindingToProto(edge.env, bindingsIndex, m)
		inputs := make([]int32, 0, len(edge.inputs))
		for _, in := range edge.inputs {
			inIndex, ok := nodesIndex[in]
			if !ok {
				log.Fatalf("unknown input node %v", in)

			}
			inputs = append(inputs, inIndex)
		}
		outputs := make([]int32, 0, len(edge.outputs))
		for _, out := range edge.outputs {
			outIndex, ok := nodesIndex[out]
			if !ok {
				log.Fatalf("unknown output node %v", out)
			}
			outputs = append(outputs, outIndex)
		}

		m.Builds = append(m.Builds, &pb.Build{
			Rule:          ruleIdx,
			Pool:          poolIdx,
			Env:           bindingIdx,
			Inputs:        inputs,
			Outputs:       outputs,
			ImplicitDeps:  int32(edge.implicitDeps),
			OrderOnlyDeps: int32(edge.orderOnlyDeps),
			ImplicitOuts:  int32(edge.implicitOuts),
		})
	}
	return m
}

func ruleToProto(r *rule, rulesIndex map[*rule]int32, m *pb.State) int32 {
	i, ok := rulesIndex[r]
	if ok {
		return i
	}
	rule := &pb.Rule{
		Name: r.name,
	}
	names := make([]string, 0, len(r.bindings))
	for k := range r.bindings {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, name := range names {
		rule.Bindings = append(rule.Bindings, &pb.Rule_Binding{
			Name:  name,
			Value: evalStringToProto(r.bindings[name]),
		})
	}
	i = int32(len(m.Rules))
	rulesIndex[r] = i
	m.Rules = append(m.Rules, rule)
	return i
}

func evalStringToProto(es EvalString) *pb.Rule_EvalString {
	evalStr := &pb.Rule_EvalString{
		Tokens: make([]*pb.Rule_EvalString_Token, 0, len(es.s)),
	}
	for _, s := range es.s {
		t := &pb.Rule_EvalString_Token{}
		switch s.t {
		case tokenStrLiteral:
			t.TokenType = pb.Rule_EvalString_Token_LITERAL
		case tokenStrVariable:
			t.TokenType = pb.Rule_EvalString_Token_VARIABLE
		default:
			log.Fatalf("unexpected tokenStrType %v", s.t)
		}
		t.TokenValue = s.s
		evalStr.Tokens = append(evalStr.Tokens, t)
	}
	return evalStr
}

func bindingToProto(bindingEnv *BindingEnv, bindingsIndex map[*BindingEnv]int32, m *pb.State) int32 {
	i, ok := bindingsIndex[bindingEnv]
	if ok {
		return i
	}
	binding := &pb.BindingEnv{}
	names := make([]string, 0, len(bindingEnv.bindings))
	for k := range bindingEnv.bindings {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, name := range names {
		binding.Bindings = append(binding.Bindings, &pb.BindingEnv_Binding{
			Name:  name,
			Value: []byte(bindingEnv.bindings[name]),
		})
	}
	if bindingEnv.parent != nil {
		binding.Parent = bindingToProto(bindingEnv.parent, bindingsIndex, m)
	}
	i = int32(len(m.Bindings))
	bindingsIndex[bindingEnv] = i
	m.Bindings = append(m.Bindings, binding)
	return i
}

func (s *State) fromProto(ctx context.Context, m *pb.State) {
	started := time.Now()
	defer func() {
		clog.Infof(ctx, "ninja state from proto %s", time.Since(started))
	}()
	// clog.Infof(ctx, "state proto:\n%s", m)

	bindings := make([]*BindingEnv, len(m.Bindings))
	for i, be := range m.Bindings {
		bindings[i] = &BindingEnv{
			bindings: make(map[string]string, len(be.Bindings)),
		}
		for _, b := range be.Bindings {
			bindings[i].bindings[b.Name] = string(b.Value)
		}
		if i != 0 {
			bindings[i].parent = bindings[be.Parent]
		}
	}

	pools := make([]*Pool, len(m.Pools))
	for i, p := range m.Pools {
		switch p.Name {
		case "":
			pools[i] = defaultPool
			continue
		case "console":
			pools[i] = consolePool
			continue
		}
		pool := &Pool{
			name:  p.Name,
			depth: int(p.Depth),
		}
		pools[i] = pool
		s.pools.Store(p.Name, pool)
	}

	rules := make([]*rule, len(m.Rules))
	for i, r := range m.Rules {
		if r.Name == "phony" {
			rules[i] = phonyRule
			continue
		}
		rule := &rule{
			name:     r.Name,
			bindings: make(map[string]EvalString, len(r.Bindings)),
		}
		for _, be := range r.Bindings {
			rule.bindings[be.Name] = evalStringFromProto(be.Value)
		}
		rules[i] = rule
	}

	nodes := make([]*Node, len(m.Targets))
	for i, t := range m.Targets {
		node := &Node{
			path: t.Pathname,
			outs: make([]*Edge, 0, t.NumOuts),
		}
		nodes[i] = node
		s.paths.Store(t.Pathname, node)
	}

	s.edges = make([]*Edge, len(m.Builds))
	for i, b := range m.Builds {
		edge := &Edge{
			rule:          rules[b.Rule],
			pool:          pools[b.Pool],
			env:           bindings[b.Env],
			inputs:        make([]*Node, 0, len(b.Inputs)),
			outputs:       make([]*Node, 0, len(b.Outputs)),
			implicitDeps:  int(b.ImplicitDeps),
			orderOnlyDeps: int(b.OrderOnlyDeps),
			implicitOuts:  int(b.ImplicitOuts),
		}
		for _, in := range b.Inputs {
			node := nodes[in]
			node.outs = append(node.outs, edge)
			edge.inputs = append(edge.inputs, node)
		}
		for _, out := range b.Outputs {
			node := nodes[out]
			node.inEdge = edge
			edge.outputs = append(edge.outputs, node)
		}
		s.edges[i] = edge
	}

	for _, d := range m.Defaults {
		node := nodes[d]
		s.defaults = append(s.defaults, node)
	}

	s.filenames = m.Filenames
}

func evalStringFromProto(evalStr *pb.Rule_EvalString) EvalString {
	es := EvalString{
		s: make([]tokenStr, 0, len(evalStr.Tokens)),
	}
	for _, t := range evalStr.Tokens {
		var tt tokenStrType
		switch t.TokenType {
		case pb.Rule_EvalString_Token_LITERAL:
			tt = tokenStrLiteral
		case pb.Rule_EvalString_Token_VARIABLE:
			tt = tokenStrVariable
		default:
			log.Fatalf("unexpected token str: %v", t.TokenType)
		}
		es.s = append(es.s, tokenStr{
			t: tt,
			s: t.TokenValue,
		})
	}
	return es
}
