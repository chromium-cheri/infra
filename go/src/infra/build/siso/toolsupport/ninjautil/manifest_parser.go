// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"time"

	log "github.com/golang/glog"

	"infra/build/siso/o11y/clog"
)

// ManifestParser parses Ninja manifests. (i.e. .ninja files)
type ManifestParser struct {
	// Stores all information found while parsing the .ninja file.
	state *State
	// current state.bindings.
	env *BindingEnv

	poolIDs map[string]poolID

	// current rule bindings
	rules *ruleBinding
	// Lexer instance used to parse the .ninja file.
	lexer *lexer

	depth int
}

// NewManifestParser creates a new manifest parser.
func NewManifestParser(state *State) *ManifestParser {
	rules := newRuleBinding(nil)
	rules.addRule("phony", phonyRuleID)
	return &ManifestParser{
		state: state,
		env:   &BindingEnv{id: rootBindingID, state: state},
		poolIDs: map[string]poolID{
			"":        defaultPoolID,
			"console": consolePoolID,
		},
		rules: rules,
	}
}

// Load loads the Ninja manifest given an fname.
func (p *ManifestParser) Load(ctx context.Context, fname string) error {
	// loading full graph from db is not so fast. ~5s
	started := time.Now()
	buf, err := os.ReadFile(fname)
	if err != nil {
		return err
	}
	err = p.parse(ctx, &lexer{fname: fname, buf: buf})
	if err != nil {
		return err
	}
	if p.depth > 0 {
		return nil
	}
	err = p.computeDefaults(ctx)
	if err != nil {
		return err
	}
	clog.Infof(ctx, "parse done in %s: %v", time.Since(started), err)
	go func() {
		err = p.state.save(ctx, fname)
		clog.Warningf(ctx, "save build graph: %v", err)
	}()
	return err
}

func (p *ManifestParser) parse(ctx context.Context, l *lexer) error {
	p.state.filenames = append(p.state.filenames, l.fname)
	p.lexer = l
	for {
		tok, err := l.Next()
		if err != nil {
			return err
		}
		if log.V(5) {
			clog.Infof(ctx, "token %T %q", tok, tok)
		}
		switch tok := tok.(type) {
		case tokenPool:
			err := p.parsePool()
			if err != nil {
				return err
			}
		case tokenBuild:
			err := p.parseEdge()
			if err != nil {
				return err
			}
		case tokenRule:
			err := p.parseRule()
			if err != nil {
				return err
			}
		case tokenDefault:
			err := p.parseDefault()
			if err != nil {
				return err
			}
		case tokenIdent:
			l.Back()
			name, letval, err := p.parseLet()
			if err != nil {
				return err
			}
			val := string(letval.Evaluate(p.env))
			// TODO(ukai): check ninja version if name == "ninja_required_version"
			p.env.addBinding(name, val)
		case tokenInclude:
			err := p.parseFileInclude(ctx, false)
			if err != nil {
				return err
			}
		case tokenSubninja:
			err := p.parseFileInclude(ctx, true)
			if err != nil {
				return err
			}
		case tokenEOF:
			return nil
		case tokenNewline:
		default:
			return l.errorf("unexpected %T %q", tok, tok)
		}
	}
}

func (p *ManifestParser) computeDefaults(ctx context.Context) error {
	if len(p.state.defaults) > 0 {
		return nil
	}
	// compute defaults by root nodes.
	// RootNodes returns root nodes, that are nodes without output actions.
	// (Hence can be considered final artifacts, i.e. other nodes will not use root nodes as inputs.)
	var roots []NodeID
	for _, e := range p.state.edges {
		for _, out := range e.outputs {
			if len(p.state.nodes[out].outs) == 0 {
				roots = append(roots, out)
			}
		}
	}
	if len(p.state.edges) != 0 && len(roots) == 0 {
		return fmt.Errorf("could not determine root nodes of build graph. no edge?")
	}
	p.state.defaults = roots
	return nil
}

func (p *ManifestParser) parsePool() error {
	// After the `pool` keyword, a pool is defined by the pool name, a newline,
	// and a `depth` variable set to the limit of concurrent actions.
	//
	// For example, a pool named "my_pool" limited to 4 concurrent actions would look like the below snippet:
	//
	// ```
	// pool my_pool
	//   depth = 4
	// ```
	name, err := p.lexer.Ident()
	if err != nil {
		return err
	}
	err = p.expectToken(tokenNewline{})
	if err != nil {
		return err
	}
	depth := -1
	for p.lexer.Peek(tokenIndent{}) {
		key, value, err := p.parseLet()
		if err != nil {
			return err
		}
		switch key {
		case "depth":
			ds := string(value.Evaluate(p.env))
			depth, err = strconv.Atoi(ds)
			if err != nil || depth < 0 {
				return p.lexer.errorf("invalid pool depth %s: %v", value, err)
			}
		default:
			return p.lexer.errorf("unexpected variable %q", key)
		}
	}
	if depth < 0 {
		return p.lexer.errorf("expected 'depth =' line")
	}
	if !p.addPool(name.String(), depth) {
		return p.lexer.errorf("duplicate pool %q", name)
	}
	return nil
}

func (p *ManifestParser) parseEdge() error {
	// After the `build` keyword, an edge (action) is defined by a space-separated list of output files,
	// a colon `:`, and a space-separated list of inputs. That is, the format:
	// `build outputs: rulename inputs`
	//
	// - For example, an edge that builds `foo.o` using the `cc` rule with the input `foo.c` would look like:
	//   `build foo.o: cc foo.c`
	// - Implicit dependencies (i.e. deps that will not be expanded to $in for the action) may be added to the end
	//   with the format `| dep1 dep2 .. depn`.
	// - Order-only dependencies (see https://crbug.com/327214#c7 for an explanation) may be added to the end
	//   with the format `|| dep1 dep2 .. depn`.
	//
	// For further reading, see the Ninja manual: https://ninja-build.org/manual.html#_build_statements
	//
	// This `build` line may be followed by an indented set of `variable = value` lines.
	// For example, given the previous `foo.o` action:
	//
	// ```
	// build foo.o: cc foo.c
	//   foo = bar
	//   baz - qux
	// ```
	var outs []EvalString
	out, err := p.lexer.Path()
	if err != nil {
		return err
	}
	for !out.empty() {
		outs = append(outs, out)
		out, err = p.lexer.Path()
		if err != nil {
			return err
		}
	}
	implicitOuts := 0
	if p.lexer.Peek(tokenPipe{}) {
		for {
			out, err := p.lexer.Path()
			if err != nil {
				return err
			}
			if out.empty() {
				break
			}
			outs = append(outs, out)
			implicitOuts++
		}
	}
	if len(outs) == 0 {
		return p.lexer.errorf("expected path")
	}

	// Output list should be followed by a colon.
	err = p.expectToken(tokenColon{})
	if err != nil {
		return err
	}

	// Colon should be followed by a rule name that is known.
	ruleName, err := p.lexer.Ident()
	if err != nil {
		return p.lexer.errorf("expected build command name: %v", err)
	}
	rule, ok := p.rules.lookupRule(ruleName.String())
	if !ok {
		return p.lexer.errorf("unknown build rule %s", ruleName)
	}

	// Rule name should be followed by a list of inputs.
	var ins []EvalString
	for {
		in, err := p.lexer.Path()
		if err != nil {
			return err
		}
		if in.empty() {
			break
		}
		ins = append(ins, in)
	}

	// Implicit dependencies come after the single pipe `|`.
	implicit := 0
	if p.lexer.Peek(tokenPipe{}) {
		for {
			in, err := p.lexer.Path()
			if err != nil {
				return err
			}
			if in.empty() {
				break
			}
			ins = append(ins, in)
			implicit++
		}
	}

	// Order-only dependencies come after the double pipe `||`.
	orderOnly := 0
	if p.lexer.Peek(tokenPipe2{}) {
		for {
			in, err := p.lexer.Path()
			if err != nil {
				return err
			}
			if in.empty() {
				break
			}
			ins = append(ins, in)
			orderOnly++
		}
	}

	err = p.expectToken(tokenNewline{})
	if err != nil {
		return err
	}

	// If there is an indented block directly after the `build` line, start reading variables.
	hasIndent := p.lexer.Peek(tokenIndent{})
	env := p.env
	if hasIndent {
		env = p.newBindingEnv(env)
	}
	for hasIndent {
		key, val, err := p.parseLet()
		if err != nil {
			return err
		}
		env.addBinding(key, string(val.Evaluate(env)))
		hasIndent = p.lexer.Peek(tokenIndent{})
	}

	// Finished parsing.
	// Add a new Edge to current state and begin populating it.
	edgeID, edge := p.newEdge(rule, env.id)
	// Populate this Edge with the properties we collected above.
	poolName := edge.Binding("pool")
	if poolName != "" {
		pool, ok := p.lookupPool(poolName)
		if !ok {
			return p.lexer.errorf("unknown pool name %q", poolName)
		}
		edge.edge.pool = pool
	}
	edge.edge.outputs = make([]NodeID, 0, len(outs))
	for _, out := range outs {
		path := bytes.TrimPrefix(out.Evaluate(env), []byte("./"))
		nodeID, node := p.node(path)
		// Nodes can only have one incoming edge
		if node.inEdge != 0 {
			return p.lexer.errorf("multiple rules generate %s", path)
		}
		edge.edge.outputs = append(edge.edge.outputs, nodeID)
		node.inEdge = edgeID
	}
	edge.edge.implicitOuts = implicitOuts
	edge.edge.inputs = make([]NodeID, 0, len(ins))
	for _, in := range ins {
		path := bytes.TrimPrefix(in.Evaluate(env), []byte("./"))
		nodeID, node := p.node(path)
		edge.edge.inputs = append(edge.edge.inputs, nodeID)
		node.outs = append(node.outs, edgeID)
	}
	edge.edge.implicitDeps = implicit
	edge.edge.orderOnlyDeps = orderOnly
	return nil
}

func (p *ManifestParser) parseRule() error {
	// After the `rule` keyword, a rule is defined with the name of the rule, and an indented set of
	// `variable = value` lines specific to rules. For example, `command` is always expected to be set.
	//
	// For example, a rule named "cc" which runs gcc may look like the below snippet:
	//
	// ```
	// rule cc
	//   command = gcc -Wall -c $in -o $out
	// ```
	name, err := p.lexer.Ident()
	if err != nil {
		return p.lexer.errorf("expected rule name")
	}
	err = p.expectToken(tokenNewline{})
	if err != nil {
		return err
	}
	_, found := p.rules.lookupRuleCurrentScope(name.String())
	if found {
		return p.lexer.errorf("duplicate rule %q", name)
	}
	ruleID, rule := p.newRule(name.String())
	for p.lexer.Peek(tokenIndent{}) {
		key, value, err := p.parseLet()
		if err != nil {
			return err
		}
		// TODO(ukai): check reserved binding?
		rule.addBinding(key, value)
	}
	if rule.hasBinding("rspfile") != rule.hasBinding("rspfile_content") {
		return p.lexer.errorf("rspfile and rspfile_content need to be both specified")
	}
	if !rule.hasBinding("command") {
		return p.lexer.errorf("expected 'command =' line")
	}
	p.rules.addRule(rule.name, ruleID)
	return nil
}

func (p *ManifestParser) parseDefault() error {
	// After the `default` keyword, one or more default targets are defined by a space-separated list of target names.
	// For example, `default foo bar` specifies that `foo` and `bar` will be built by default.
	v, err := p.lexer.Path()
	if err != nil {
		return err
	}
	if v.empty() {
		return p.lexer.errorf("expected target name")
	}
	for {
		path := string(v.Evaluate(p.env))
		path = filepath.Clean(path)
		err := p.addDefault(path)
		if err != nil {
			return p.lexer.errorf("%v", err)
		}
		v, err = p.lexer.Path()
		if err != nil {
			return err
		}
		if v.empty() {
			break
		}
	}
	return p.expectToken(tokenNewline{})
}

func (p *ManifestParser) parseLet() (string, EvalString, error) {
	// A variable is set using the `variable = value` syntax.
	name, err := p.lexer.Ident()
	if err != nil {
		return "", EvalString{}, p.lexer.errorf("expected vairable name: %v", err)
	}
	err = p.expectToken(tokenEq{})
	if err != nil {
		return "", EvalString{}, err
	}
	value, err := p.lexer.VarValue()
	if err != nil {
		return "", EvalString{}, err
	}
	return name.String(), value, nil
}

func (p *ManifestParser) parseFileInclude(ctx context.Context, newScope bool) error {
	// .ninja files may be included, either as part of a new scope, or in the current scope.
	// Using the `include` keyword includes in the current scope, similar to a C #include statement.
	// Using the `subninja` keyword includes in a new scope, that is, variables and rules may be used
	// from the current .ninja files, however its scope won't affect the parent .ninja file.
	s, err := p.lexer.Path()
	if err != nil {
		return err
	}
	path := string(s.Evaluate(p.env))

	op := "include"
	subparser := NewManifestParser(p.state)
	if newScope {
		subparser.env = p.newBindingEnv(p.env)
		subparser.poolIDs = p.poolIDs
		subparser.rules = newRuleBinding(p.rules)
		op = "subninja"
	} else {
		subparser.env = p.env
		subparser.poolIDs = p.poolIDs
		subparser.rules = p.rules
	}
	subparser.depth = p.depth + 1

	select {
	case <-ctx.Done():
		clog.Warningf(ctx, "interrupted in ninja build parser: %v", context.Cause(ctx))
		return fmt.Errorf("interrupted in ninja builder parser: %w", context.Cause(ctx))
	default:
	}
	start := time.Now()
	err = subparser.Load(ctx, path)
	if err != nil {
		clog.Errorf(ctx, "Failed %s %s %s: %v", op, path, time.Since(start), err)

		return err
	}
	if log.V(1) {
		clog.Infof(ctx, "%s %s %s", op, path, time.Since(start))
	}

	err = p.expectToken(tokenNewline{})
	if err != nil {
		return err
	}
	return nil
}

func (p *ManifestParser) expectToken(want token) error {
	got, err := p.lexer.Next()
	if err != nil {
		return err
	}
	if reflect.TypeOf(got) != reflect.TypeOf(want) {
		return p.lexer.errorf("expected %T, got %T (%s)", want, got, got)
	}
	return nil
}

func (p *ManifestParser) newBindingEnv(parent *BindingEnv) *BindingEnv {
	i := len(p.state.bindings)
	p.state.bindings = append(p.state.bindings, bindingEnv{
		bindings: make(map[string]string),
		parent:   parent.id,
	})
	return &BindingEnv{
		id:    bindingID(i),
		state: p.state,
	}
}

// returned node pointer would be valid until next node call.
func (p *ManifestParser) node(path []byte) (NodeID, *Node) {
	s := p.state
	n, ok := s.paths[string(path)]
	if ok {
		return n, &s.nodes[n]
	}
	pathStr := string(path)
	n = NodeID(len(s.nodes))
	s.nodes = append(s.nodes, Node{path: pathStr})
	s.paths[pathStr] = n
	return n, &s.nodes[n]
}

func (p *ManifestParser) addDefault(path string) error {
	s := p.state
	n, ok := s.paths[path]
	if !ok {
		return fmt.Errorf("unknown target %q", path)
	}
	s.defaults = append(s.defaults, n)
	return nil
}

// returned edge pointer would be valid until next newEdge.
func (p *ManifestParser) newEdge(rule ruleID, binding bindingID) (EdgeID, *Edge) {
	s := p.state
	e := EdgeID(len(s.edges))
	s.edges = append(s.edges, edge{
		rule: rule,
		env:  binding,
	})
	return e, &Edge{edge: &s.edges[e], state: s}
}

// returned rule pointer would be valid until next newRule.
func (p *ManifestParser) newRule(name string) (ruleID, *rule) {
	s := p.state
	n := ruleID(len(s.rules))
	s.rules = append(s.rules, rule{
		name:     name,
		bindings: make(map[string]EvalString),
	})
	return n, &s.rules[n]
}

func (p *ManifestParser) addPool(name string, depth int) bool {
	_, ok := p.poolIDs[name]
	if ok {
		return false
	}
	s := p.state
	pid := poolID(len(s.pools))
	s.pools = append(s.pools, pool{name: name, depth: depth})
	p.poolIDs[name] = pid
	return true
}

func (p *ManifestParser) lookupPool(name string) (poolID, bool) {
	pid, ok := p.poolIDs[name]
	return pid, ok
}
