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
	"runtime/trace"
	"strconv"
	"time"

	log "github.com/golang/glog"
	"golang.org/x/sync/errgroup"

	"infra/build/siso/o11y/clog"
)

type multipleRulesError struct {
	target string
}

func (e multipleRulesError) Error() string {
	return fmt.Sprintf("multiple rules generates %s", e.target)
}

// fileState stores per-file states.
type fileState struct {
	edges     []*Edge
	defaults  []*Node
	filenames []string
}

// fileParser is a parser of a ninja manifest file.
type fileParser struct {
	state  *State
	parent *scope
	scope  scope

	sema chan struct{}

	fname  string
	buf    []byte
	full   chunk
	chunks []chunk

	subninjas []string

	fileState fileState

	// allocations
	ruleArena    arena[rule]
	edgeArena    arena[Edge]
	poolArena    arena[Pool]
	varArena     arena[evalString]
	bindingArena arena[binding]
}

func (p *fileParser) parseFile(ctx context.Context, fname string) error {
	t := time.Now()
	p.fname = fname
	p.fileState.filenames = append(p.fileState.filenames, fname)
	var err error
	trace.WithRegion(ctx, "ninja.readfile", func() {
		var buf []byte
		buf, err = os.ReadFile(p.fname)
		if err != nil {
			return
		}
		clog.Infof(ctx, "readfile %q: %v: %s", p.fname, err, time.Since(t))
		p.buf = buf
	})

	t = time.Now()
	err = p.parse(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", fname, err)
	}
	clog.Infof(ctx, "parse %s -> %q: %v: %s", p.fname, p.subninjas, err, time.Since(t))
	return nil
}

func (p *fileParser) parse(ctx context.Context) error {
	defer trace.StartRegion(ctx, "ninja.parse").End()
	t := time.Now()
	p.chunks = splitIntoChunks(ctx, p.buf)
	clog.Infof(ctx, "split %s %d: %s", p.fname, len(p.chunks), time.Since(t))

	t = time.Now()
	err := p.parseChunks(ctx)
	clog.Infof(ctx, "parse %s %v: %s", p.fname, err, time.Since(t))
	if err != nil {
		return err
	}

	t = time.Now()
	p.alloc(ctx)
	clog.Infof(ctx, "alloc %s: %s", p.fname, time.Since(t))

	t = time.Now()
	err = p.setup(ctx)
	clog.Infof(ctx, "setup %s %v: %s", p.fname, err, time.Since(t))
	if err != nil {
		return err
	}

	t = time.Now()
	err = p.parseVars(ctx)
	clog.Infof(ctx, "vars %s %v: %s", p.fname, err, time.Since(t))
	if err != nil {
		return err
	}

	t = time.Now()
	err = p.buildGraph(ctx)
	clog.Infof(ctx, "build graph %s %v: %s", p.fname, err, time.Since(t))
	if err != nil {
		return err
	}

	t = time.Now()
	err = p.finalize(ctx)
	clog.Infof(ctx, "finalize %s %v: %s", p.fname, err, time.Since(t))
	if err != nil {
		return err
	}
	return nil
}

// parseChunks parses chunks into statements and counts for allocs concurrently.
func (p *fileParser) parseChunks(ctx context.Context) error {
	defer trace.StartRegion(ctx, "ninja.parseChunks").End()
	var eg errgroup.Group
	for i := range p.chunks {
		eg.Go(func() error {
			p.sema <- struct{}{}
			defer func() { <-p.sema }()

			return p.chunks[i].parse(ctx, p.buf)
		})
	}
	return eg.Wait()
}

// alloc allocates arenas.
func (p *fileParser) alloc(ctx context.Context) {
	defer trace.StartRegion(ctx, "ninja.alloc").End()
	p.full.start = 0
	p.full.end = len(p.buf)
	for i := range p.chunks {
		ch := &p.chunks[i]
		p.full.nvar += ch.nvar
		p.full.nvarbinding += ch.nvarbinding
		p.full.nrule += ch.nrule
		p.full.nrulevar += ch.nrulevar
		p.full.nbuild += ch.nbuild
		p.full.nbuildvar += ch.nbuildvar
		p.full.npool += ch.npool
		p.full.npoolvar += ch.npoolvar
		p.full.ndefault += ch.ndefault
		p.full.ninclude += ch.ninclude
		p.full.nsubninja += ch.nsubninja
		p.full.ncomment += ch.ncomment
	}

	p.ruleArena.reserve(p.full.nrule)
	p.edgeArena.reserve(p.full.nbuild)
	p.poolArena.reserve(p.full.npool)
	p.varArena.reserve(p.full.nvar)
	p.bindingArena.reserve(p.full.nrulevar + p.full.nbuildvar + p.full.nvarbinding)

	p.scope.rules = make(map[string]*rule, p.full.nrule)
	p.scope.bindings = newShardBindings(p.full.nvar)
	p.scope.parent = p.parent

	clog.Infof(ctx, "alloc rule=%d edge=%d pool=%d var=%d binding=%d+%d+%d", p.full.nrule, p.full.nbuild, p.full.npool, p.full.nvar, p.full.nrulevar, p.full.nbuildvar, p.full.nvarbinding)

	for i := range p.chunks {
		ch := &p.chunks[i]
		ch.nodemap = p.state.nodeMap.localNodeMap()
		ch.edgeArena = p.edgeArena.chunk(ch.nbuild)
		ch.varArena = p.varArena.chunk(ch.nvar)
		ch.bindingArena = p.bindingArena.chunk(ch.nrulevar + ch.nbuildvar + ch.nvarbinding)
		ch.outPaths = make([][]byte, 0, 65536)
		ch.inPaths = make([][]byte, 0, 65536)
		ch.validationPaths = make([][]byte, 0, 4)
		ch.edgePathSlab = newSlab[*Node](128 * 1024)
		if log.V(2) {
			clog.Infof(ctx, "chunk#%d edge:%d", i, ch.edgeArena.len())
		}
	}
}

func (p *fileParser) setup(ctx context.Context) error {
	defer trace.StartRegion(ctx, "ninja.setup").End()
	var buf bytes.Buffer
	var err error
	for i := range p.chunks {
		ch := &p.chunks[i]
		for i := 0; i < len(ch.statements); {
			st := ch.statements[i]
			if log.V(2) {
				clog.Infof(ctx, "%d %s\n", i, st.t)
			}
			switch st.t {
			case statementVarDecl:
				err = p.parseBindingName(ctx, ch, i, &p.scope)
				if err != nil {
					return err
				}
				i++
				continue

			case statementPool:
				i, err = p.parsePool(ctx, ch, i, &buf)
				if err != nil {
					return err
				}
				continue

			case statementRule:
				i, err = p.parseRule(ctx, ch, i)
				if err != nil {
					return err
				}
				continue

			case statementBuild:
				// parse build later concurrently
				i = ch.skipStatement(i+1, statementBuildVar)
				continue

			case statementDefault:
				// TODO: after build graph and fail if target not found?
				err := p.parseDefault(ctx, ch, i, &buf)
				if err != nil {
					return err
				}
				i++
				continue
			case statementInclude:
				i++
				continue
			case statementSubninja:
				err := p.parseSubninja(ctx, ch, i, &buf)
				if err != nil {
					return err
				}
				i++
				continue
			default:
				return fmt.Errorf("line:%d bad statement? %s %q", lineno(p.buf, st.s), st.t, p.buf[st.s:st.e])
			}
		}
	}
	return nil
}

// parseVars parses binding values
func (p *fileParser) parseVars(ctx context.Context) error {
	defer trace.StartRegion(ctx, "ninja.parseVars").End()
	var eg errgroup.Group
	for i := range p.chunks {
		ch := &p.chunks[i]
		eg.Go(func() error {
			p.sema <- struct{}{}
			defer func() { <-p.sema }()

			return p.parseVarsInChunk(ctx, ch)
		})
	}
	return eg.Wait()
}

func (p *fileParser) parseVarsInChunk(ctx context.Context, ch *chunk) error {
	if log.V(1) {
		clog.Infof(ctx, "parseVarsInChunk statements=%d", len(ch.statements))
	}
	for i := 0; i < len(ch.statements); {
		st := ch.statements[i]
		switch st.t {
		case statementVarDecl:
			err := p.parseBindingValue(ctx, ch, i, &p.scope)
			if err != nil {
				return err
			}
			i++
			continue

		case statementPool:
			i = ch.skipStatement(i+1, statementPoolVar)
			continue
		case statementRule:
			i = ch.skipStatement(i+1, statementRuleVar)
			continue
		case statementBuild:
			i = ch.skipStatement(i+1, statementBuildVar)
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

// buildGraph parses build statements and rule bindings concurrently.
func (p *fileParser) buildGraph(ctx context.Context) error {
	defer trace.StartRegion(ctx, "ninja.buildGraph").End()
	var eg errgroup.Group
	for i := range p.chunks {
		ch := &p.chunks[i]
		eg.Go(func() error {
			p.sema <- struct{}{}
			defer func() { <-p.sema }()

			return p.buildGraphInChunk(ctx, ch)
		})
	}
	return eg.Wait()
}

// finalize finalizes a file parsing.
func (p *fileParser) finalize(ctx context.Context) error {
	defer trace.StartRegion(ctx, "ninja.finalize").End()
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

// buildGraphInChunk parses build statements and rule bindings in chunk.
func (p *fileParser) buildGraphInChunk(ctx context.Context, ch *chunk) error {
	if log.V(1) {
		clog.Infof(ctx, "buildGraphInChunk statements=%d", len(ch.statements))
	}
	var buf bytes.Buffer
	var err error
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
			i, err = p.parseRuleBindings(ctx, ch, i)
			if err != nil {
				return err
			}
			continue

		case statementBuild:
			i, err = p.parseBuild(ctx, ch, i, &buf)
			if err != nil {
				return fmt.Errorf("line:%d failed to parse edge: %w", lineno(p.buf, st.s), err)
			}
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

func (p *fileParser) parseBuild(ctx context.Context, ch *chunk, i int, buf *bytes.Buffer) (int, error) {
	st := ch.statements[i]
	edge := ch.edgeArena.new()

	outs := ch.outPaths[:0]
	pp := newPathParser(p.buf[st.v:st.e])
	outs, _, err := pp.pathList(ctx, outs)
	if err != nil {
		return 0, fmt.Errorf("parse outs: %w", err)
	}
	implicitOuts := 0
	if pp.pipe() {
		outs, implicitOuts, err = pp.pathList(ctx, outs)
		if err != nil {
			return 0, fmt.Errorf("parse implicit outs: %w", err)
		}
	}
	if len(outs) == 0 {
		return 0, fmt.Errorf("expected path")
	}
	ch.outPaths = outs

	if !pp.colon() {
		return 0, fmt.Errorf("expected ':'")
	}
	ruleName, err := pp.ident()
	if err != nil {
		return 0, fmt.Errorf("expect rule: %w", err)
	}
	if log.V(1) {
		clog.Infof(ctx, "rule %q", ruleName)
	}
	rule, ok := p.scope.lookupRule(ruleName)
	if !ok {
		return 0, fmt.Errorf("unknown build rule %q", ruleName)
	}
	edge.rule = rule

	ins := ch.inPaths[:0]
	ins, _, err = pp.pathList(ctx, ins)
	if err != nil {
		return 0, fmt.Errorf("parse ins: %w", err)
	}
	implicit := 0
	if pp.pipe() {
		ins, implicit, err = pp.pathList(ctx, ins)
		if err != nil {
			return 0, fmt.Errorf("parse implicit ins: %w", err)
		}
	}
	orderOnly := 0
	if pp.pipe2() {
		ins, orderOnly, err = pp.pathList(ctx, ins)
		if err != nil {
			return 0, fmt.Errorf("parse order only: %w", err)
		}
	}
	ch.inPaths = ins

	validations := ch.validationPaths[:0]
	if pp.pipeAt() {
		validations, _, err = pp.pathList(ctx, validations)
		if err != nil {
			return 0, fmt.Errorf("parse validations: %w", err)
		}
	}
	ch.validationPaths = validations

	edge.env.scope = &p.scope
	edge.env.bindings = ch.bindingArena.slice(ch.countStatement(i+1, statementBuildVar))[:0]
	i, err = p.parseBindings(ctx, ch, i+1, statementBuildVar, &edge.env)
	if err != nil {
		return 0, fmt.Errorf("parse bindings: %w", err)
	}
	poolVar := edge.env.scope.lookupVar([]byte("pool"))
	poolName := poolVar.evaluate(buf)
	if len(poolName) > 0 {
		pool, ok := p.state.lookupPool(poolName)
		if !ok {
			return 0, fmt.Errorf("unknown pool name %q", poolName)
		}
		edge.pool = pool
	}
	edge.outputs = ch.edgePathSlab.slice(len(outs))[:0]
	for _, out := range outs {
		if log.V(2) {
			clog.Infof(ctx, "outs %q", out)
		}
		n, err := p.targetNode(ctx, ch, &edge.env, buf, out)
		if err != nil {
			return 0, err
		}
		if !n.setInEdge(edge) {
			return 0, multipleRulesError{target: n.path}
		}
		edge.outputs = append(edge.outputs, n)
	}
	edge.implicitOuts = implicitOuts
	edge.inputs = ch.edgePathSlab.slice(len(ins))[:0]
	for _, in := range ins {
		if log.V(2) {
			clog.Infof(ctx, "ins %q", in)
		}
		n, err := p.targetNode(ctx, ch, &edge.env, buf, in)
		if err != nil {
			return 0, err
		}
		edge.inputs = append(edge.inputs, n)
		n.nouts.Add(1)
		// link out edge later
	}
	edge.implicitDeps = implicit
	edge.orderOnlyDeps = orderOnly

	for _, v := range validations {
		n, err := p.targetNode(ctx, ch, &edge.env, buf, v)
		if err != nil {
			return 0, err
		}
		edge.validations = append(edge.validations, n)
		n.nvalidations.Add(1)
		// link out validations later
	}
	return i, nil
}

func (p *fileParser) targetNode(ctx context.Context, ch *chunk, env evalEnv, buf *bytes.Buffer, target []byte) (*Node, error) {
	target, err := evaluate(env, buf, target)
	if err != nil {
		return nil, fmt.Errorf("evaluate %q: %w", target, err)
	}
	target = bytes.TrimPrefix(target, []byte("./"))
	return ch.nodemap.node(target), nil
}

type pathParser struct {
	buf []byte
	pos int

	// put charmap locally
	nonLiteralChar charmap
	whitespaceChar charmap
}

func newPathParser(buf []byte) *pathParser {
	return &pathParser{
		buf:            buf,
		nonLiteralChar: nonLiteralChar,
		whitespaceChar: whitespaceChar,
	}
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

func (p *pathParser) pathList(ctx context.Context, pl [][]byte) ([][]byte, int, error) {
	n := 0
	for {
		path, err := p.path(ctx)
		if err != nil {
			return pl, n, err
		}
		if len(path) == 0 {
			break
		}
		/*
			if log.V(2) {
				clog.Infof(ctx, "pathList#%d: %s", n, string(path))
			}*/
		pl = append(pl, path)
		n++
	}
	/*
		if log.V(2) {
			clog.Infof(ctx, "pathList: %d", n)
		}
	*/
	return pl, n, nil
}

func (p *pathParser) path(ctx context.Context) ([]byte, error) {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if len(p.buf[p.pos:]) == 0 {
		return nil, nil
	}
	buf := p.buf[p.pos:]
	/*
		if log.V(3) {
			clog.Infof(ctx, "buf: %q", buf[:min(len(buf), 40)])
		}
	*/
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
	// need to validate?
	return name, nil
}

func (p *fileParser) parseEvalString(ctx context.Context, val *evalString) error {
	i := skipSpaces(val.v, 0, whitespaceChar)
	val.v = val.v[i:]
	svc := simpleVarnameChar
loop:
	for i := 0; i < len(val.v); i++ {
		j := bytes.IndexByte(val.v[i:], '$')
		if j < 0 {
			break
		}
		i += j
		if i+1 >= len(val.v) {
			return fmt.Errorf("invalid $-escape")
		}
		ch := val.v[i+1]
		switch ch {
		case ' ', '\t', ':', '$', '\n':
			i++
			continue loop
		case '\r':
			if i+2 >= len(val.v) || val.v[i+2] != '\n' {
				return fmt.Errorf("invalid $-escape for \\r")
			}
			i += 2
			continue loop
		case '{':
			j := bytes.IndexByte(val.v[i+2:], '}')
			if j < 0 {
				return fmt.Errorf("unclosed ${")
			}
			varname := val.v[i+2 : i+2+j]
			if val.varrefs != nil {
				if len(val.varrefs)+1 <= cap(val.varrefs) {
					val.varrefs = val.varrefs[:len(val.varrefs)+1]
					val.varrefs[len(val.varrefs)-1].name = varname
				} else {
					clog.Infof(ctx, "alloc for varrefs: %q: %d+1, %d", varname, len(val.varrefs), cap(val.varrefs))
					val.varrefs = append(val.varrefs, binding{name: varname})
				}
			}
			i = i + 2 + j
			continue loop
		}
		// simplevar?
		if !svc.contains(ch) {
			return fmt.Errorf("invalid $-escape %q in %q", ch, val.v)
		}
		for j := i + 1; j < len(val.v); j++ {
			if !svc.contains(val.v[j]) {
				varname := val.v[i+1 : j]
				if val.varrefs != nil {
					val.varrefs = append(val.varrefs, binding{name: varname})
				}
				i = j - 1
				break
			}
		}
	}
	val.v = bytes.TrimSuffix(val.v, []byte("\r\n"))
	val.v = bytes.TrimSuffix(val.v, []byte("\n"))
	return nil
}

// statement is a statement in ninja file.
type statement struct {
	s   int // start position
	e   int // end position
	t   statementType
	v   int         // position after keyword, or '='
	n   int         // vars for var
	val *evalString // binding value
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

	nodemap *localNodeMap

	edgeArena    arena[Edge]
	varArena     arena[evalString]
	bindingArena arena[binding]

	outPaths        [][]byte
	inPaths         [][]byte
	validationPaths [][]byte
	edgePathSlab    slab[*Node]

	nvar, nvarbinding int
	nrule, nrulevar   int
	nbuild, nbuildvar int
	npool, npoolvar   int
	ndefault          int
	ninclude          int
	nsubninja         int
	ncomment          int
}

func splitIntoChunks(ctx context.Context, buf []byte) []chunk {
	chunkCount := runtime.NumCPU()
	chunkSize := max(1024*1024, len(buf)/chunkCount+1)

	chunks := make([]chunk, 0, chunkCount)
	start := 0
	for start < len(buf) {
		next := min(start+chunkSize, len(buf))
		next = nextChunk(buf, next)
		nlines := bytes.Count(buf[start:next], []byte{'\n'})
		if log.V(2) {
			clog.Infof(ctx, "chunk %d..%d", start, next)
		}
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
			// escaped $\n
			continue
		}
		if i >= 3 && buf[i-3] == '$' && buf[i-2] == '\r' {
			// escaped $\r\n
			continue
		}
		if i >= len(buf) { // EOF
			return i
		}
		switch ch := buf[i]; ch {
		case ' ', '\t', '#', '\r', '\n':
			// bindings, comment or empty line.
			continue
		}
		return i
	}
}

// parse parses chunk into statements and counts for allocations.
func (ch *chunk) parse(ctx context.Context, buf []byte) error {
	t := time.Now()
	var lastStatement statementType
loop:
	for i := ch.start; i < len(buf) && i < ch.end; {
		if log.V(3) {
			clog.Infof(ctx, "next %d; %q\n", i, buf[i:i+1])
		}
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
			ch.ncomment++
			continue

		case ' ', '\t':
			e := findNextLine(buf, i)
			var st statementType
			switch lastStatement {
			case statementBuild:
				st = statementBuildVar
				ch.nbuildvar++
			case statementPool:
				st = statementPoolVar
				ch.npoolvar++
			case statementRule:
				st = statementRuleVar
				ch.nrulevar++
			default:
				return fmt.Errorf("line:%d: unexpected indent: %q", lineno(buf, i), buf[i:e])
			}
			v := bytes.IndexByte(buf[i:e], '=')
			if v < 0 {
				// TODO: ignore empty line?
				return fmt.Errorf("line:%d: wrong var binding? %q", lineno(buf, i), buf[i:e])
			}
			n := countVars(buf[i+v+1 : e])
			ch.statements = append(ch.statements, statement{
				s: i,
				e: e,
				t: st,
				v: i + v,
				n: n,
			})
			i = e
			ch.nvar++
			if st != statementRuleVar {
				ch.nvarbinding += n
			}
			continue

		case 'b':
			v, ok := isStatement(buf, i, []byte("build"))
			if ok {
				e := findNextLine(buf, i)
				ch.statements = append(ch.statements, statement{
					s: i,
					e: e,
					t: statementBuild,
					v: v,
				})
				if log.V(2) {
					clog.Infof(ctx, "build: %q", buf[i:e])
				}
				i = e
				lastStatement = statementBuild
				ch.nbuild++
				continue
			}
		case 'd':
			v, ok := isStatement(buf, i, []byte("default"))
			if ok {
				e := findNextLine(buf, i)
				if log.V(2) {
					clog.Infof(ctx, "default: %q", buf[i:e])
				}
				ch.statements = append(ch.statements, statement{
					s: i,
					e: e,
					t: statementDefault,
					v: v,
				})
				i = e
				lastStatement = statementDefault
				ch.ndefault++
				continue
			}
		case 'i':
			v, ok := isStatement(buf, i, []byte("include"))
			if ok {
				e := findNextLine(buf, i)
				ch.statements = append(ch.statements, statement{
					s: i,
					e: e,
					t: statementInclude,
					v: v,
				})
				i = e
				lastStatement = statementInclude
				ch.ninclude++
				// TODO: load & parse include file
				continue
			}
		case 'p':
			v, ok := isStatement(buf, i, []byte("pool"))
			if ok {
				e := findNextLine(buf, i)
				ch.statements = append(ch.statements, statement{
					s: i,
					e: e,
					t: statementPool,
					v: v,
				})
				i = e
				lastStatement = statementPool
				ch.npool++
				continue
			}
		case 'r':
			v, ok := isStatement(buf, i, []byte("rule"))
			if ok {
				e := findNextLine(buf, i)
				ch.statements = append(ch.statements, statement{
					s: i,
					e: e,
					t: statementRule,
					v: v,
				})
				i = e
				lastStatement = statementRule
				ch.nrule++
				continue
			}
		case 's':
			v, ok := isStatement(buf, i, []byte("subninja"))
			if ok {
				e := findNextLine(buf, i)
				ch.statements = append(ch.statements, statement{
					s: i,
					e: e,
					t: statementSubninja,
					v: v,
				})
				i = e
				lastStatement = statementSubninja
				ch.nsubninja++
				continue
			}
		}
		// var decl
		e := findNextLine(buf, i)
		v := bytes.IndexByte(buf[i:], '=')
		if v < 0 {
			return fmt.Errorf("line:%d: wrong var decl? %q", lineno(buf, i), buf[i:e])
		}
		n := countVars(buf[i+v : e])
		ch.statements = append(ch.statements, statement{
			s: i,
			e: e,
			t: statementVarDecl,
			v: i + v,
			n: n,
		})
		i = e
		ch.nvar++
		ch.nvarbinding += n
	}

	if log.V(1) {
		clog.Infof(ctx, "scan var:%d binding:%d rule:%d+%d build:%d+%d pool:%d+%d default:%d include:%d subninja:%d comment:%d: %s",
			ch.nvar, ch.nvarbinding, ch.nrule, ch.nrulevar,
			ch.nbuild, ch.nbuildvar,
			ch.npool, ch.npoolvar,
			ch.ndefault, ch.ninclude, ch.nsubninja, ch.ncomment,
			time.Since(t))
	}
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

func (p *fileParser) parseBindingName(ctx context.Context, ch *chunk, i int, env evalEnv) error {
	st := ch.statements[i]
	name, err := p.parseName(st.s, st.v)
	if err != nil {
		return fmt.Errorf("line:%d invalid var name: %q: %w", lineno(p.buf, st.s), p.buf[st.s:st.e], err)
	}
	val := ch.varArena.new()
	val.varrefs = ch.bindingArena.slice(st.n)[:0]
	val.v = p.buf[st.v+1 : st.e]
	st.val = val
	ch.statements[i] = st
	env.setVar(name, val)
	return nil
}

func (p *fileParser) parseBindingValue(ctx context.Context, ch *chunk, i int, env evalEnv) error {
	st := ch.statements[i]
	// clog.Infof(ctx, "binding value %q = %q", p.buf[st.s:st.v], st.val.v)
	err := p.parseEvalString(ctx, st.val)
	if err != nil {
		return fmt.Errorf("line:%d invalid var value: %q: %w", lineno(p.buf, st.s), st.val.v, err)
	}
	for i, ref := range st.val.varrefs {
		st.val.varrefs[i].value = env.lookupVar(ref.name)
	}
	return nil
}

func (p *fileParser) parseBindings(ctx context.Context, ch *chunk, i int, t statementType, env evalEnv) (int, error) {
	for ; i < len(ch.statements); i++ {
		st := ch.statements[i]
		if st.t != t {
			break
		}
		name, err := p.parseName(st.s, st.v)
		if err != nil {
			return 0, fmt.Errorf("line:%d invalid var name: %q: %w", lineno(p.buf, st.s), p.buf[st.s:st.e], err)
		}
		// p.buf[st.v] == '='
		val := ch.varArena.new()
		switch t {
		case statementRuleVar, statementBuildVar:
		default:
			val.varrefs = ch.bindingArena.slice(st.n)[:0]
		}
		val.v = p.buf[st.v+1 : st.e]
		err = p.parseEvalString(ctx, val)
		if err != nil {
			return 0, fmt.Errorf("line:%d invalid var value: %q: %w", lineno(p.buf, st.s), p.buf[st.s:st.e], err)
		}
		for i, ref := range val.varrefs {
			val.varrefs[i].value = env.lookupVar(ref.name)
		}
		env.setVar(name, val)
	}
	return i, nil
}

func (p *fileParser) parsePool(ctx context.Context, ch *chunk, i int, buf *bytes.Buffer) (int, error) {
	st := ch.statements[i]
	name, err := p.parseName(st.v, st.e)
	if err != nil {
		return 0, fmt.Errorf("line:%d invalid pool name %q: %w", lineno(p.buf, st.s), p.buf[st.v:st.e], err)
	}
	scope := &bindingScope{scope: &p.scope}
	i, err = p.parseBindings(ctx, ch, i+1, statementPoolVar, scope)
	if err != nil {
		return 0, err
	}
	v := scope.lookupVar([]byte("depth"))
	if v == nil {
		return 0, fmt.Errorf("line:%d expect 'depth=' line", lineno(p.buf, st.s))
	}
	buf.Reset()
	value := v.evaluate(buf)
	depth, err := strconv.Atoi(string(value))
	if err != nil || depth < 0 {
		return 0, fmt.Errorf("line:%d invalid pool depth %q: %w", lineno(p.buf, st.s), value, err)
	}
	if depth < 0 {
		return 0, fmt.Errorf("line:%d expected 'depth=' line for pool=%s", lineno(p.buf, st.s), name)
	}
	pool := p.poolArena.new()
	pool.name = string(name)
	pool.depth = depth
	p.state.addPool(pool)
	return i, nil
}

func (p *fileParser) parseRule(ctx context.Context, ch *chunk, i int) (int, error) {
	st := ch.statements[i]
	s, err := p.parseName(st.v, st.e)
	if err != nil {
		return 0, fmt.Errorf("line:%d invalid rule name %q: %w", lineno(p.buf, st.s), p.buf[st.v:st.e], err)
	}
	name := string(s)
	if log.V(1) {
		clog.Infof(ctx, "rule %q", name)
	}
	rule := p.ruleArena.new()
	rule.name = name
	p.scope.setRule(rule)
	// parse rule var later concurrently
	i = ch.skipStatement(i+1, statementRuleVar)
	return i, nil
}

func (p *fileParser) parseRuleBindings(ctx context.Context, ch *chunk, i int) (int, error) {
	st := ch.statements[i]
	s, err := p.parseName(st.v, st.e)
	if err != nil {
		return 0, fmt.Errorf("line:%d invalid rule name %q: %w", lineno(p.buf, st.s), p.buf[st.v:st.e], err)
	}
	rule, ok := p.scope.rules[string(s)]
	if !ok {
		return 0, fmt.Errorf("line:%d undefined rule? %q", lineno(p.buf, st.s), s)
	}
	rule.bindings = ch.bindingArena.slice(ch.countStatement(i+1, statementRuleVar))[:0]
	if log.V(1) {
		clog.Infof(ctx, "rule var %q", s)
	}
	i, err = p.parseBindings(ctx, ch, i+1, statementRuleVar, rule)
	return i, err
}

func (p *fileParser) parseDefault(ctx context.Context, ch *chunk, i int, buf *bytes.Buffer) error {
	st := ch.statements[i]
	pp := pathParser{
		buf:            p.buf[st.v:st.e],
		nonLiteralChar: nonLiteralChar,
		whitespaceChar: whitespaceChar,
	}
	paths, _, err := pp.pathList(ctx, nil)
	if err != nil {
		return fmt.Errorf("line:%d bad default %w", lineno(p.buf, st.s), err)
	}
	for _, path := range paths {
		n, err := p.targetNode(ctx, ch, &p.scope, buf, path)
		if err != nil {
			return fmt.Errorf("line:%d bad default evaluate %q: %w", lineno(p.buf, st.s), path, err)
		}
		p.fileState.defaults = append(p.fileState.defaults, n)
	}
	return nil
}

func (p *fileParser) parseSubninja(ctx context.Context, ch *chunk, i int, buf *bytes.Buffer) error {
	st := ch.statements[i]
	pp := pathParser{
		buf:            p.buf[st.v:st.e],
		nonLiteralChar: nonLiteralChar,
		whitespaceChar: whitespaceChar,
	}
	paths, _, err := pp.pathList(ctx, nil)
	if err != nil {
		return fmt.Errorf("line:%d bad subninja %w", lineno(p.buf, st.s), err)
	}
	if len(paths) != 1 {
		return fmt.Errorf("line:%d bad subninja paths=%d", lineno(p.buf, st.s), len(paths))
	}
	subninja, err := evaluate(&p.scope, buf, paths[0])
	if err != nil {
		return fmt.Errorf("line:%d bad subninja evaluate %q: %w", lineno(p.buf, st.s), paths[0], err)
	}
	subninja = bytes.TrimPrefix(subninja, []byte("./"))
	p.subninjas = append(p.subninjas, string(subninja))
	return nil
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

func lineno(buf []byte, i int) int {
	n := bytes.Count(buf, []byte{'\n'})
	return n + 1
}
