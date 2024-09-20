// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"

	"golang.org/x/sync/errgroup"
)

type fileState struct {
	edges     []*Edge
	defaults  []*Node
	filenames []string
}

type fileParser struct {
	state  *State
	parent *scope
	scope  scope

	fname  string
	buf    []byte
	full   chunk
	chunks []chunk

	subninjas []string

	fileState fileState

	// allocations
	ruleArena     arena[rule]
	edgeArena     arena[Edge]
	edgePathArena arena[*Node]
	poolArena     arena[Pool]
	varArena      arena[bindingVar]
	bindingArena  arena[binding]
}

func (p *fileParser) parseFile(ctx context.Context, fname string) error {
	t := time.Now()
	p.fname = fname
	p.fileState.filenames = append(p.fileState.filenames, fname)
	buf, err := os.ReadFile(p.fname)
	if err != nil {
		return err
	}
	fmt.Printf("readfile %q: %v: %s\n", p.fname, err, time.Since(t))
	p.buf = buf

	t = time.Now()
	err = p.parse(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("parse %s -> %q: %v: %s\n", p.fname, p.subninjas, err, time.Since(t))
	return nil
}

func (p *fileParser) parse(ctx context.Context) error {
	t := time.Now()
	p.chunks = splitIntoChunks(p.buf)
	fmt.Printf("split %s %d: %s\n", p.fname, len(p.chunks), time.Since(t))

	t = time.Now()
	err := p.parseChunks()
	fmt.Printf("parse %s %v: %s\n", p.fname, err, time.Since(t))
	if err != nil {
		return fmt.Errorf("%s: %w", p.fname, err)
	}

	t = time.Now()
	err = p.setup(ctx)
	fmt.Printf("setup %s %v: %s\n", p.fname, err, time.Since(t))
	if err != nil {
		return fmt.Errorf("%s: %w", p.fname, err)
	}

	t = time.Now()
	err = p.buildGraph()
	fmt.Printf("build graph %s %v: %s\n", p.fname, err, time.Since(t))
	if err != nil {
		return fmt.Errorf("%s: %w", p.fname, err)
	}

	t = time.Now()
	err = p.finalize(ctx)
	fmt.Printf("finalize %s %v: %s\n", p.fname, err, time.Since(t))
	if err != nil {
		return fmt.Errorf("%s: %w", p.fname, err)
	}
	return nil
}

func (p *fileParser) parseChunks() error {
	var eg errgroup.Group
	for i := range p.chunks {
		eg.Go(func() error {
			return p.chunks[i].parse(p.buf)
		})
	}
	return eg.Wait()
}

// setup initializes parser from chunks for edge eval
//
//	allocations for rule, edge, node, vars
//	map for vars, rules
func (p *fileParser) setup(ctx context.Context) error {
	p.full.start = 0
	p.full.end = len(p.buf)
	for i := range p.chunks {
		ch := &p.chunks[i]
		p.full.nvar += ch.nvar
		p.full.nrule += ch.nrule
		p.full.nrulevar += ch.nrulevar
		p.full.nbuild += ch.nbuild
		p.full.nbuildvar += ch.nbuildvar
		p.full.nbuildouts += ch.nbuildouts
		p.full.nbuildpaths += ch.nbuildpaths
		p.full.npool += ch.npool
		p.full.npoolvar += ch.npoolvar
		p.full.ndefault += ch.ndefault
		p.full.ninclude += ch.ninclude
		p.full.nsubninja += ch.nsubninja
		p.full.ncomment += ch.ncomment
	}

	p.ruleArena.reserve(p.full.nrule)
	p.edgeArena.reserve(p.full.nbuild)
	p.edgePathArena.reserve(p.full.nbuildpaths)
	p.poolArena.reserve(p.full.npool)
	p.varArena.reserve(p.full.nvar)
	p.bindingArena.reserve(p.full.nrulevar + p.full.nbuildvar)

	p.scope.rules = make(map[string]*rule, p.full.nrule)
	p.scope.bindings = make(map[string]*bindingVar, p.full.nvar)
	p.scope.parent = p.parent

	var buf bytes.Buffer
	var err error
	for i := range p.chunks {
		ch := &p.chunks[i]
		ch.nodemap = make(map[string]*Node, ch.nbuildpaths)
		ch.edgeArena = p.edgeArena.chunk(ch.nbuild)
		ch.edgePathArena = p.edgePathArena.chunk(ch.nbuildpaths)
		ch.varArena = p.varArena.chunk(ch.nvar)
		ch.bindingArena = p.bindingArena.chunk(ch.nrulevar + ch.nbuildvar)
		// fmt.Printf("chunk edge:%d edgePath:%d\n", len(ch.edgeArena), len(ch.edgePathArena))
		for i := 0; i < len(ch.statements); {
			st := ch.statements[i]
			// fmt.Printf("%d %s\n", i, st.t)
			switch st.t {
			case statementVarDecl:
				i, err = p.parseBindings(ch, i, statementVarDecl, &p.scope)
				if err != nil {
					return err
				}
				continue

			case statementPool:
				name, err := p.parseName(st.v, st.e)
				if err != nil {
					return fmt.Errorf("line:%d invalid pool name %q: %v", lineno(p.buf, st.s), p.buf[st.v:st.e], err)
				}
				depth := -1
				scope := &bindingScope{scope: &p.scope}
				i, err = p.parseBindings(ch, i+1, statementPoolVar, scope)
				if err != nil {
					return err
				}
				v := scope.lookupVar([]byte("depth"))
				if v == nil {
					return fmt.Errorf("line:%d expect 'depth=' line", lineno(p.buf, st.s))
				}
				buf.Reset()
				value := evaluateVar(&buf, v)
				depth, err = strconv.Atoi(string(value))
				if err != nil || depth < 0 {
					return fmt.Errorf("line:%d invalid pool depth %q: %w", value, err)
				}
				if depth < 0 {
					return fmt.Errorf("line:%d expected 'depth=' line for pool=%s", lineno(p.buf, st.s), name)
				}
				pool := p.poolArena.new()
				pool.name = string(name)
				pool.depth = depth
				p.state.addPool(pool)
				continue

			case statementRule:
				s, err := p.parseName(st.v, st.e)
				if err != nil {
					return fmt.Errorf("line:%d invalid rule name %q: %w", lineno(p.buf, st.s), p.buf[st.v:st.e], err)
				}
				name := string(s)
				// fmt.Printf("rule %q\n", name)
				rule := p.ruleArena.new()
				rule.name = name
				p.scope.rules[name] = rule
				// parse rule var later concurrently
				i = ch.skipStatement(i+1, statementRuleVar)
				continue

			case statementBuild:
				// parse build later concurrently
				i = ch.skipStatement(i+1, statementBuildVar)
				continue
			case statementDefault:
				pp := pathParser{
					buf:            p.buf[st.v:st.e],
					nonLiteralChar: nonLiteralChar,
					whitespaceChar: whitespaceChar,
				}
				paths, _, err := pp.pathList(nil)
				if err != nil {
					return fmt.Errorf("line:%d bad default %w", lineno(p.buf, st.s), err)
				}
				var buf bytes.Buffer
				for _, path := range paths {
					target, err := evaluate(&p.scope, &buf, path)
					if err != nil {
						return fmt.Errorf("line:%d bad default evaluate %q: %w", lineno(p.buf, st.s), path, err)
					}
					target = bytes.TrimPrefix(target, []byte("./"))
					// not yet set in ch.nodemap
					n := p.state.nodeMap.node(target)
					p.fileState.defaults = append(p.fileState.defaults, n)
				}
				i++
				continue
			case statementInclude:
				i++
				continue
			case statementSubninja:
				pp := pathParser{
					buf:            p.buf[st.v:st.e],
					nonLiteralChar: nonLiteralChar,
					whitespaceChar: whitespaceChar,
				}
				paths, _, err := pp.pathList(nil)
				if err != nil {
					return fmt.Errorf("line:%d bad subninja %w", lineno(p.buf, st.s), err)
				}
				if len(paths) != 1 {
					return fmt.Errorf("line:%d bad subninja paths=%d", lineno(p.buf, st.s), len(paths))
				}
				var buf bytes.Buffer
				subninja, err := evaluate(&p.scope, &buf, paths[0])
				if err != nil {
					return fmt.Errorf("line:%d bad subninja evaluate %q: %w", lineno(p.buf, st.s), paths[0], err)
				}
				subninja = bytes.TrimPrefix(subninja, []byte("./"))
				p.subninjas = append(p.subninjas, string(subninja))
				i++
				continue
			default:
				return fmt.Errorf("line:%d bad statement? %s %q", lineno(p.buf, st.s), st.t, p.buf[st.s:st.e])
			}
		}
	}
	return nil
}

func (p *fileParser) buildGraph() error {
	var eg errgroup.Group
	for i := range p.chunks {
		ch := &p.chunks[i]
		eg.Go(func() error {
			return p.buildGraphInChunk(ch)
		})
	}
	return eg.Wait()
}

func (p *fileParser) finalize(ctx context.Context) error {
	p.fileState.edges = make([]*Edge, 0, p.edgeArena.len())
	for i := range p.edgeArena.used() {
		edge := p.edgeArena.at(i)
		if edge.rule != nil {
			p.fileState.edges = append(p.fileState.edges, edge)
		}
	}
	p.state.mergeFileState(&p.fileState)
	return nil
}

func (p *fileParser) buildGraphInChunk(ch *chunk) error {
	// fmt.Printf("buildGraphInChunk statements=%d\n", len(ch.statements))
	for i := 0; i < len(ch.statements); {
		st := ch.statements[i]
		switch st.t {
		case statementVarDecl:
			i++
			continue
		case statementPool:
			i = ch.skipStatement(i+1, statementPoolVar)
			continue

		case statementRule:
			s, err := p.parseName(st.v, st.e)
			if err != nil {
				return fmt.Errorf("line:%d invalid rule name %q: %w", lineno(p.buf, st.s), p.buf[st.v:st.e], err)
			}
			name := string(s)
			rule, ok := p.scope.rules[name]
			if !ok {
				return fmt.Errorf("line:%d undefined rule? %q", lineno(p.buf, st.s), name)
			}
			rule.bindings = ch.bindingArena.slice(ch.countStatement(i+1, statementRuleVar))[:0]
			// fmt.Printf("rule var %q\n", name)
			i, err = p.parseBindings(ch, i+1, statementRuleVar, rule)
			if err != nil {
				return err
			}
			continue

		case statementBuild:
			next, err := p.parseEdge(ch, i)
			if err != nil {
				return fmt.Errorf("line:%d failed to parse edge: %w", lineno(p.buf, st.s), err)
			}
			// fmt.Printf("build %d->%d\n", i, next)
			i = next
			continue

		case statementDefault:
			i++
			continue
		case statementInclude:
			i++
			continue
		case statementSubninja:
			i++
			continue
		default:
			return fmt.Errorf("line:%d bad statement? %s %q", lineno(p.buf, st.s), st.t, p.buf[st.s:st.e])
		}
	}
	return nil
}

func (p *fileParser) parseEdge(ch *chunk, i int) (int, error) {
	st := ch.statements[i]
	edge := ch.edgeArena.new()

	var buf bytes.Buffer

	paths := make([][]byte, st.n+st.m+1)
	outs := paths[:0]
	pp := pathParser{
		buf:            p.buf[st.v:st.e],
		nonLiteralChar: nonLiteralChar,
		whitespaceChar: whitespaceChar,
	}
	outs, _, err := pp.pathList(outs)
	if err != nil {
		return 0, fmt.Errorf("parse outs: %w", err)
	}
	implicitOuts := 0
	if pp.pipe() {
		outs, implicitOuts, err = pp.pathList(outs)
		if err != nil {
			return 0, fmt.Errorf("parse implicit outs: %w", err)
		}
	}
	if len(outs) == 0 {
		return 0, fmt.Errorf("expected path")
	}

	if !pp.colon() {
		return 0, fmt.Errorf("expected :")
	}
	ruleName, err := pp.ident()
	if err != nil {
		return 0, fmt.Errorf("expect rule: %w", err)
	}
	// fmt.Printf("rule %q\n", ruleName)
	rule, ok := p.scope.lookupRule(ruleName)
	if !ok {
		return 0, fmt.Errorf("unknown build rule %q", ruleName)
	}
	edge.rule = rule
	// fmt.Printf("build rule %s\n", rule.name)

	ins := paths[len(outs):len(outs)]
	ins, _, err = pp.pathList(ins)
	if err != nil {
		return 0, fmt.Errorf("parse ins: %w", err)
	}
	implicit := 0
	if pp.pipe() {
		ins, implicit, err = pp.pathList(ins)
		if err != nil {
			return 0, fmt.Errorf("parse implicit ins: %w", err)
		}
	}
	orderOnly := 0
	if pp.pipe2() {
		ins, orderOnly, err = pp.pathList(ins)
		if err != nil {
			return 0, fmt.Errorf("parse order only: %w", err)
		}
	}

	validations := paths[len(outs)+len(ins) : len(outs)+len(ins)]
	if pp.pipeAt() {
		validations, _, err = pp.pathList(validations)
		if err != nil {
			return 0, fmt.Errorf("parse validations: %w", err)
		}
	}
	edge.env.scope = &p.scope
	edge.env.bindings = ch.bindingArena.slice(ch.countStatement(i+1, statementBuildVar))[:0]
	i, err = p.parseBindings(ch, i+1, statementBuildVar, &edge.env)
	if err != nil {
		return 0, fmt.Errorf("parse bindings: %w", err)
	}
	poolName := edge.Binding("pool")
	if poolName != "" {
		pool, ok := p.state.LookupPool(poolName)
		if !ok {
			return 0, fmt.Errorf("unknown pool name %q", poolName)
		}
		edge.pool = pool
	}
	edge.outputs = ch.edgePathArena.slice(len(outs))[:0]
	for _, out := range outs {
		// fmt.Printf("outs %q\n", out)
		out, err := evaluate(&edge.env, &buf, out)
		if err != nil {
			return 0, fmt.Errorf("evaluate %q: %w", out, err)
		}
		path := bytes.TrimPrefix(out, []byte("./"))
		n, ok := ch.nodemap[string(path)]
		if !ok {
			n = p.state.nodeMap.node(path)
			ch.nodemap[n.path] = n
		}
		if !n.setInEdge(edge) {
			return 0, fmt.Errorf("multiple rules generates %s", path)
		}
		ch.nodemap[n.path] = n
		edge.outputs = append(edge.outputs, n)
	}
	edge.implicitOuts = implicitOuts
	edge.inputs = ch.edgePathArena.slice(len(ins))[:0]
	for _, in := range ins {
		// fmt.Printf("ins %q\n", in)
		in, err := evaluate(&edge.env, &buf, in)
		if err != nil {
			return 0, fmt.Errorf("evaluate %q: %w", in, err)
		}
		path := bytes.TrimPrefix(in, []byte("./"))
		n, ok := ch.nodemap[string(path)]
		if !ok {
			n = p.state.nodeMap.node(path)
			ch.nodemap[n.path] = n
		}
		edge.inputs = append(edge.inputs, n)
		n.nouts.Add(1)
		// link out edge later
	}
	edge.implicitDeps = implicit
	edge.orderOnlyDeps = orderOnly

	for _, v := range validations {
		v, err := evaluate(&edge.env, &buf, v)
		if err != nil {
			return 0, fmt.Errorf("evaluate %q: %w", v, err)
		}
		path := bytes.TrimPrefix(v, []byte("./"))
		n, ok := ch.nodemap[string(path)]
		if !ok {
			n = p.state.nodeMap.node(path)
			ch.nodemap[n.path] = n
		}
		edge.validations = append(edge.validations, n)
		n.nvalidations.Add(1)
		// link out validations later
	}
	return i, nil
}

type pathParser struct {
	buf            []byte
	pos            int
	nonLiteralChar charmap
	whitespaceChar charmap
}

func (p *pathParser) ident() ([]byte, error) {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if len(p.buf[p.pos:]) == 0 {
		return nil, fmt.Errorf("no ident")
	}
	buf := p.buf[p.pos:]
	e := skipBytesAny(buf, varnameChar)
	p.pos += e
	return buf[:e], nil
}

func (p *pathParser) pathList(pl [][]byte) ([][]byte, int, error) {
	n := 0
	for {
		path, err := p.path()
		if err != nil {
			return pl, n, err
		}
		if len(path) == 0 {
			break
		}
		// fmt.Printf("pathList#%d: %s\n", n, string(path))
		pl = append(pl, path)
		n++
	}
	// fmt.Printf("pathList: %d\n", n)
	return pl, n, nil
}

func skipSpaces(buf []byte, pos int, whitespaceChar charmap) int {
	n := 0
	for {
		i := skipBytesAny(buf[pos+n:], whitespaceChar)
		n += i
		if len(buf) == pos+n {
			return n
		}
		if buf[pos+n] != '$' {
			return n
		}
		if pos+n+1 < len(buf) {
			switch buf[pos+n+1] {
			case '\n', ' ', '\t':
				n += 2
				continue
			case '\r':
				if pos+n+2 < len(buf) && buf[pos+n+2] == '\n' {
					n += 3
					continue
				}
			}
		}
		return n
	}
}

func (p *pathParser) path() ([]byte, error) {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if len(p.buf[p.pos:]) == 0 {
		return nil, nil
	}
	buf := p.buf[p.pos:]
	// fmt.Printf("buf: %q\n", buf[:min(len(buf), 40)])
	i = 0
	for {
		n := indexBytesAny(buf[i:], p.nonLiteralChar)
		if i+n == len(buf) {
			p.pos += len(buf)
			return buf, nil
		}
		if i+n-1 < 0 {
			return nil, nil
		}
		if buf[i+n-1] == '$' {
			// escaped
			if bytes.HasPrefix(buf[i+n:], []byte("\r\n")) {
				i = n + 2
				continue
			}
			i = n + 1
			continue
		}
		p.pos += i + n
		return buf[:i+n], nil
	}
}

func (p *pathParser) colon() bool {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if p.pos == len(p.buf) {
		return false
	}
	if p.buf[p.pos] != ':' {
		return false
	}
	p.pos++
	return true
}

func (p *pathParser) pipe() bool {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if p.pos == len(p.buf) {
		return false
	}
	if p.buf[p.pos] != '|' {
		return false
	}
	if p.pos+1 == len(p.buf) {
		p.pos++
		return true
	}
	switch p.buf[p.pos+1] {
	case '|': // ||
		return false
	case '@': // |@
		return false
	}
	p.pos++
	return true
}

func (p *pathParser) pipe2() bool {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if p.pos == len(p.buf) {
		return false
	}
	if p.buf[p.pos] != '|' {
		return false
	}
	if p.pos+1 == len(p.buf) {
		return false
	}
	switch p.buf[p.pos+1] {
	case '|':
		p.pos += 2
		return true
	}
	return false
}

func (p *pathParser) pipeAt() bool {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if p.pos == len(p.buf) {
		return false
	}
	if p.buf[p.pos] != '|' {
		return false
	}
	if p.pos+1 == len(p.buf) {
		return false
	}
	switch p.buf[p.pos+1] {
	case '@':
		p.pos += 2
		return true
	}
	return false
}

func (p *fileParser) parseName(s, e int) ([]byte, error) {
	name := p.buf[s:e]
	name = bytes.TrimSpace(name)
	// TODO: validate
	return name, nil
}

func (p *fileParser) parseVarValue(v *bindingVar, s, e, n int) error {
	value := p.buf[s:e]
	i := skipSpaces(value, 0, whitespaceChar)
	v.varrefs = make([]binding, n)
	value = value[i:]
	svc := simpleVarnameChar
loop:
	for i := 0; i < len(value); i++ {
		// fmt.Printf("varValue:%q in %q\n", value[i], value[i:min(40, len(value))])
		switch ch := value[i]; ch {
		case '$':
			if i+1 >= len(value) {
				return fmt.Errorf("invalid $-escape")
			}
			ch := value[i+1]
			switch ch {
			case ' ', '\t', ':', '$', '\n':
				i++
				continue loop
			case '\r':
				if i+2 >= len(value) || value[i+2] != '\n' {
					return fmt.Errorf("invalid $-escape for \\r")
				}
				i += 2
				continue loop
			case '{':
				j := bytes.IndexByte(value[i+2:], '}')
				if j < 0 {
					return fmt.Errorf("unclosed ${")
				}
				varname := value[i+2 : i+2+j]
				v.varrefs = append(v.varrefs, binding{name: varname})
				i = i + 2 + j
				continue loop
			}
			// simplevar?
			if !svc.contains(ch) {
				return fmt.Errorf("invalid $-escape %q in %q", ch, value)
			}
			for j := i + 1; j < len(value); j++ {
				if !svc.contains(value[j]) {
					varname := value[i+1 : j]
					v.varrefs = append(v.varrefs, binding{name: varname})
					i = j - 1
					break
				}
			}
		}
	}
	value = bytes.TrimSpace(value)
	if len(value) > 0 && value[len(value)-1] == '$' {
		value = value[:len(value)-1]
	}
	v.v = value
	return nil
}

type statement struct {
	s, e int
	t    statementType
	v    int
	n    int // vars for var, outs for build
	m    int // ins for build
}

type statementType int

const (
	statementNone statementType = iota
	statementVarDecl
	statementPool
	statementPoolVar
	statementRule
	statementRuleVar
	statementBuild
	statementBuildVar
	statementDefault
	statementInclude
	statementSubninja
)

func (s statementType) String() string {
	switch s {
	case statementVarDecl:
		return "var-decl"
	case statementPool:
		return "pool"
	case statementPoolVar:
		return "pool-var"
	case statementRule:
		return "rule"
	case statementRuleVar:
		return "rule-var"
	case statementBuild:
		return "build"
	case statementBuildVar:
		return "build-var"
	case statementDefault:
		return "default"
	case statementInclude:
		return "include"
	case statementSubninja:
		return "subninja"
	}
	return fmt.Sprintf("unknown[%d]", int(s))
}

type chunk struct {
	start, end int

	statements []statement
	// TODO: includes

	nodemap map[string]*Node

	edgeArena     arena[Edge]
	nodeArena     arena[Node]
	edgePathArena arena[*Node]
	varArena      arena[bindingVar]
	bindingArena  arena[binding]

	nvar                    int
	nrule, nrulevar         int
	nbuild, nbuildvar       int
	nbuildouts, nbuildpaths int
	npool, npoolvar         int
	ndefault                int
	ninclude                int
	nsubninja               int
	ncomment                int
}

func splitIntoChunks(buf []byte) []chunk {
	chunkCount := runtime.NumCPU()
	chunkSize := max(1024*1024, len(buf)/chunkCount+1)

	chunks := make([]chunk, 0, chunkCount)
	start := 0
	for start < len(buf) {
		next := min(start+chunkSize, len(buf))
		next = nextChunk(buf, next)
		nlines := bytes.Count(buf[start:next], []byte{'\n'})
		// fmt.Printf("chunk %d..%d\n", start, next)
		chunks = append(chunks, chunk{
			start:      start,
			end:        next,
			statements: make([]statement, 0, nlines),
		})
		start = next
	}
	return chunks
}

func nextChunk(buf []byte, i int) int {
	for {
		n := bytes.IndexByte(buf[i:], '\n')
		if n < 0 { // EOF
			return len(buf)
		}
		i = i + n + 1 // step over \n
		if i >= 2 && buf[i-2] == '$' {
			continue
		}
		if i >= 3 && buf[i-3] == '$' && buf[i-2] == '\r' {
			continue
		}
		if i >= len(buf) {
			return i
		}
		switch ch := buf[i]; ch {
		case ' ', '\t', '#', '\r', '\n':
			continue
		}
		return i
	}
}

func (c *chunk) parse(buf []byte) error {
	t := time.Now()
	var lastStatement statementType
loop:
	for i := c.start; i < len(buf) && i < c.end; {
		// fmt.Printf("next %d; %q\n", i, buf[i:i+1])
		switch buf[i] {
		case '\n':
			// empty line
			i++
			continue
		case '#':
			j := bytes.IndexByte(buf[i+1:], '\n')
			if i < 0 { // each EOF
				break loop
			}
			i = i + j + 1
			c.ncomment++
			continue

		case ' ', '\t':
			e := findNextLine(buf, i)
			var st statementType
			switch lastStatement {
			case statementBuild:
				st = statementBuildVar
				c.nbuildvar++
			case statementPool:
				st = statementPoolVar
				c.npoolvar++
			case statementRule:
				st = statementRuleVar
				c.nrulevar++
			default:
				return fmt.Errorf("line:%d: unexpected indent: %q\n", lineno(buf, i), buf[i:e])
			}
			v := bytes.IndexByte(buf[i:e], '=')
			if v < 0 {
				// TODO: ignore empty line?
				return fmt.Errorf("line:%d: wrong var binding? %q\n", lineno(buf, i), buf[i:e])
			}
			n := countVars(buf[i+v+1 : e])
			c.statements = append(c.statements, statement{
				s: i,
				e: e,
				t: st,
				v: i + v,
				n: n,
			})
			i = e
			c.nvar++
			continue

		case 'b':
			v, ok := isStatement(buf, i, []byte("build"))
			if ok {
				e := findNextLine(buf, i)
				outs, ins, err := countPaths(buf[v:e])
				if err != nil {
					return fmt.Errorf("line:%d failed to parse build %q: %v", lineno(buf, i), buf[i:e], err)
				}
				c.statements = append(c.statements, statement{
					s: i,
					e: e,
					t: statementBuild,
					v: v,
					n: outs,
					m: ins,
				})
				// fmt.Printf("build: %q\n", buf[i:e])
				i = e
				lastStatement = statementBuild
				c.nbuild++
				c.nbuildouts += outs
				c.nbuildpaths += outs + ins + 1
				continue
			}
		case 'd':
			v, ok := isStatement(buf, i, []byte("default"))
			if ok {
				e := findNextLine(buf, i)
				// fmt.Printf("XXX default i=%d v=%d e=%d %q\n", i, v, e, buf[i:])
				n, _, err := countPaths(buf[v+2 : e])
				if err != nil {
					return fmt.Errorf("line:%d failed to parse default %q: %v", lineno(buf, i), buf[i:e], err)
				}
				// fmt.Printf("default: %q\n", buf[i:e])
				c.statements = append(c.statements, statement{
					s: i,
					e: e,
					t: statementDefault,
					v: v,
					n: n,
				})
				i = e
				lastStatement = statementDefault
				c.ndefault++
				continue
			}
		case 'i':
			v, ok := isStatement(buf, i, []byte("include"))
			if ok {
				e := findNextLine(buf, i)
				c.statements = append(c.statements, statement{
					s: i,
					e: e,
					t: statementInclude,
					v: v,
				})
				i = e
				lastStatement = statementInclude
				c.ninclude++
				// TODO: load & parse include file
				continue
			}
		case 'p':
			v, ok := isStatement(buf, i, []byte("pool"))
			if ok {
				e := findNextLine(buf, i)
				c.statements = append(c.statements, statement{
					s: i,
					e: e,
					t: statementPool,
					v: v,
				})
				i = e
				lastStatement = statementPool
				c.npool++
				continue
			}
		case 'r':
			v, ok := isStatement(buf, i, []byte("rule"))
			if ok {
				e := findNextLine(buf, i)
				c.statements = append(c.statements, statement{
					s: i,
					e: e,
					t: statementRule,
					v: v,
				})
				i = e
				lastStatement = statementRule
				c.nrule++
				continue
			}
		case 's':
			v, ok := isStatement(buf, i, []byte("subninja"))
			if ok {
				e := findNextLine(buf, i)
				c.statements = append(c.statements, statement{
					s: i,
					e: e,
					t: statementSubninja,
					v: v,
				})
				i = e
				lastStatement = statementSubninja
				c.nsubninja++
				continue
			}
		}
		// maybe var decl?
		e := findNextLine(buf, i)
		v := bytes.IndexByte(buf[i:], '=')
		if v < 0 {
			return fmt.Errorf("line:%d: wrong var decl? %q\n", lineno(buf, i), buf[i:e])
		}
		n := countVars(buf[i+v : e])
		c.statements = append(c.statements, statement{
			s: i,
			e: e,
			t: statementVarDecl,
			v: i + v,
			n: n,
		})
		i = e
		c.nvar++
	}

	/*
		fmt.Printf("scan var:%d rule:%d+%d build:%d+%d,%d pool:%d+%d default:%d include:%d subninja:%d comment:%d: %s\n",
			c.nvar, c.nrule, c.nrulevar, c.nbuild, c.nbuildvar, c.nbuildpaths, c.npool, c.npoolvar,
			c.ndefault, c.ninclude, c.nsubninja, c.ncomment,
			time.Since(t))
	*/
	_ = t
	return nil
}

func (ch *chunk) skipStatement(i int, t statementType) int {
	for ; i < len(ch.statements); i++ {
		ist := ch.statements[i]
		if ist.t != t {
			break
		}
	}
	return i
}

func (ch *chunk) countStatement(i int, t statementType) int {
	n := 0
	for ; i < len(ch.statements); i++ {
		ist := ch.statements[i]
		if ist.t != t {
			return n
		}
		n++
	}
	return n
}

func (p *fileParser) parseBindings(ch *chunk, i int, t statementType, b varBindings) (int, error) {
	for ; i < len(ch.statements); i++ {
		st := ch.statements[i]
		if st.t != t {
			break
		}
		name, err := p.parseName(st.s, st.v)
		if err != nil {
			return 0, fmt.Errorf("line:%d invalid var name: %q: %w", lineno(p.buf, st.s), p.buf[st.s:st.e], err)
		}
		val := ch.varArena.new()
		// fmt.Printf("binding %q\n", p.buf[st.v]) // should be =
		err = p.parseVarValue(val, st.v+1, st.e, st.n)
		if err != nil {
			return 0, fmt.Errorf("line:%d invalid var value: %q: %w", lineno(p.buf, st.s), p.buf[st.s:st.e], err)
		}
		if t != statementRuleVar {
			for i, ref := range val.varrefs {
				val.varrefs[i].value = b.lookupVar(ref.name)
			}
		}
		b.setVar(name, val)
	}
	return i, nil
}

func isStatement(buf []byte, i int, name []byte) (int, bool) {
	if !bytes.HasPrefix(buf[i:], name) {
		return -1, false
	}
	ch := buf[i+len(name)]
	switch ch {
	case ' ', '\t':
		return i + len(name) + 1, true
	}
	return -1, false
}

func findNextLine(buf []byte, s int) int {
	for {
		i := bytes.IndexByte(buf[s:], '\n')
		if i < 0 { // each EOF?
			return len(buf)
		}
		if i > 3 {
			if buf[s+i-2] == '$' && buf[s+i-1] == '\r' {
				s = s + i + 1
				continue
			}
		}
		if i > 2 {
			if buf[s+i-1] == '$' {
				s = s + i + 1
				continue
			}
		}
		return s + i + 1
	}
}

func countVars(v []byte) int {
	n := 0
	for {
		i := bytes.IndexByte(v, '$')
		if i < 0 {
			return n
		}
		if i == len(v) {
			return n
		}
		switch v[i+1] {
		case ' ', '$', ':', '\r', '\n': // escaped
			v = v[i+2:]
			continue
		}
		v = v[i+2:]
		n++
	}
}

type charmap [8]uint32

func (m *charmap) set(ch byte) {
	(*m)[ch>>5] |= 1 << uint(ch&31)
}

func (m *charmap) contains(ch byte) bool {
	return (*m)[ch>>5]&(1<<uint(ch&31)) != 0
}

// [a-zA-Z0-9_.-]
var varnameChar charmap

// [a-zA-Z0-9_-]
var simpleVarnameChar charmap

func init() {
	for ch := byte('a'); ch <= 'z'; ch++ {
		varnameChar.set(ch)
		simpleVarnameChar.set(ch)
	}
	for ch := byte('A'); ch <= 'Z'; ch++ {
		varnameChar.set(ch)
		simpleVarnameChar.set(ch)
	}
	for ch := byte('0'); ch <= '9'; ch++ {
		varnameChar.set(ch)
		simpleVarnameChar.set(ch)
	}
	varnameChar.set('_')
	varnameChar.set('.')
	varnameChar.set('-')
	simpleVarnameChar.set('_')
	simpleVarnameChar.set('-')
}

var nonLiteralChar charmap
var whitespaceChar charmap

func init() {
	for _, ch := range []byte("$ :\t\r\n|\000") {
		nonLiteralChar.set(ch)
	}
	for _, ch := range []byte(" \t\r\n") {
		whitespaceChar.set(ch)
	}
}

func indexBytesAny(buf []byte, cm charmap) int {
	for i, ch := range buf {
		if cm.contains(ch) {
			return i
		}
	}
	return len(buf)
}

func skipBytesAny(buf []byte, cm charmap) int {
	for i, ch := range buf {
		if !cm.contains(ch) {
			return i
		}
	}
	return len(buf)
}

func countPaths(buf []byte) (int, int, error) {
	svc := simpleVarnameChar
	var outs, ins int
	var colon bool
	for i := 0; i < len(buf); i++ {
		switch ch := buf[i]; ch {
		case '$':
			i++
			ch = buf[i]
			switch ch {
			case ' ', '$', ':', '\r', '\n': // $-escaped literal
				continue
			}
			if ch == '{' { // ${varname}
				vs := i + 1
				j := bytes.IndexByte(buf[vs:], '}')
				if j < 0 {
					return 0, 0, fmt.Errorf("invalid varref in %q", buf)
				}
				i = vs + j
				continue
			} else if svc.contains(ch) { // $varname
				vs := i
				ve := vs
				for ; ve < len(buf); ve++ {
					if !svc.contains(buf[ve]) {
						break
					}
				}
				i = ve
				continue
			} else {
				return 0, 0, fmt.Errorf("invalid $-escape %q in %q", ch, buf)
			}

		case ' ', '\t', ':', '|':
			pipe := ch == '|'
			for i++; i < len(buf); i++ {
				ch := buf[i]
				switch ch {
				case ' ', '\t', '|':
					continue
				}
				if pipe && ch == '@' {
					continue
				}
				break
			}
			if colon {
				ins++
			} else {
				outs++
			}
			if ch == ':' {
				colon = true
			}
		}
	}
	return outs, ins, nil
}

func lineno(buf []byte, i int) int {
	n := bytes.Count(buf, []byte{'\n'})
	return n + 1
}
