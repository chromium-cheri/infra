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
	"sync"
	"time"

	log "github.com/golang/glog"
	"golang.org/x/sync/errgroup"

	"infra/build/siso/o11y/clog"
)

// multipleRulesError is an error that multiple rules generates the same output.
type multipleRulesError struct {
	target string
}

func (e multipleRulesError) Error() string {
	return fmt.Sprintf("multiple rules generates %s", e.target)
}

// fileState stores per-file states.
type fileState struct {
	mu        sync.Mutex
	edges     []*Edge
	defaults  []*Node
	filenames []string
	subninjas []string
}

// addDefaults adds nodes for default target.
func (fs *fileState) addDefaults(nodes []*Node) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	fs.defaults = append(fs.defaults, nodes...)
}

// addSubninja adds filenames for subninja.
func (fs *fileState) addSubninja(fname string) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	fs.subninjas = append(fs.subninjas, fname)
}

// fileParser is a parser of a ninja manifest file.
type fileParser struct {
	state  *State
	parent *scope
	scope  scope

	sema chan struct{}

	fname  string
	buf    []byte
	full   chunk // for accumulated numbers from chunks
	chunks []chunk

	fileState fileState

	// allocations
	ruleArena    arena[rule]
	edgeArena    arena[Edge]
	poolArena    arena[Pool]
	bindingArena arena[binding]
}

// parseFile parses a file of fname.
func (p *fileParser) parseFile(ctx context.Context, fname string) error {
	ctx, task := trace.NewTask(ctx, "ninja:"+fname)
	defer task.End()
	p.fname = fname
	p.fileState.filenames = append(p.fileState.filenames, fname)
	t := time.Now()
	var err error
	p.buf, err = p.readFile(ctx, fname)
	if log.V(1) {
		clog.Infof(ctx, "read %s %v: %s", fname, err, time.Since(t))
	}
	if err != nil {
		return err
	}
	t = time.Now()
	err = p.parseContent(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", fname, err)
	}
	if log.V(1) {
		clog.Infof(ctx, "parseContent %s %v: %s", p.fname, err, time.Since(t))
	}
	return nil
}

// readFile reads a file of fname.
func (p *fileParser) readFile(ctx context.Context, fname string) ([]byte, error) {
	defer trace.StartRegion(ctx, "ninja.read").End()
	f, err := os.Open(fname)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	buf := make([]byte, st.Size())
	var eg errgroup.Group
	const chunkSize = 128 * 1024 * 1024
	for i := int64(0); i < int64(len(buf)); i += chunkSize {
		chunkBuf := buf[i:min(i+chunkSize, int64(len(buf)))]
		pos := i
		eg.Go(func() error {
			p.sema <- struct{}{}
			defer func() { <-p.sema }()
			f, err := os.Open(fname)
			if err != nil {
				return err
			}
			defer func() {
				_ = f.Close()
			}()
			for len(chunkBuf) > 0 {
				n, err := f.ReadAt(chunkBuf, pos)
				if err != nil {
					return err
				}
				chunkBuf = chunkBuf[n:]
				pos += int64(n)
			}
			return nil
		})
	}
	err = eg.Wait()
	if err != nil {
		return nil, err
	}
	return buf, nil
}

// parseContent parses ninja file.
func (p *fileParser) parseContent(ctx context.Context) error {
	defer trace.StartRegion(ctx, "ninja.parse").End()
	t := time.Now()
	p.chunks = splitIntoChunks(ctx, p.buf)
	if log.V(1) {
		clog.Infof(ctx, "split %s %d: %s", p.fname, len(p.chunks), time.Since(t))
	}

	t = time.Now()
	err := p.parseChunks(ctx)
	if log.V(1) {
		clog.Infof(ctx, "parse chunks %s %v: %s", p.fname, err, time.Since(t))
	}
	if err != nil {
		return err
	}

	t = time.Now()
	p.alloc(ctx)
	if log.V(1) {
		clog.Infof(ctx, "alloc %s: %s", p.fname, time.Since(t))
	}

	t = time.Now()
	err = p.setup(ctx)
	if log.V(1) {
		clog.Infof(ctx, "setup %s %v: %s", p.fname, err, time.Since(t))
	}
	if err != nil {
		return err
	}

	t = time.Now()
	err = p.buildGraph(ctx)
	if log.V(1) {
		clog.Infof(ctx, "build graph %s %v: %s", p.fname, err, time.Since(t))
	}
	if err != nil {
		return err
	}

	t = time.Now()
	err = p.finalize(ctx)
	if log.V(1) {
		clog.Infof(ctx, "finalize %s %v: %s", p.fname, err, time.Since(t))
	}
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

			return p.chunks[i].parseChunk(ctx)
		})
	}
	return eg.Wait()
}

// alloc allocates arenas.
func (p *fileParser) alloc(ctx context.Context) {
	defer trace.StartRegion(ctx, "ninja.alloc").End()
	p.full.start = 0
	p.full.end = len(p.buf)
	pos := 0
	for i := range p.chunks {
		ch := &p.chunks[i]
		p.full.nvar += ch.nvar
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
		for j := range ch.statements {
			ch.statements[j].pos = pos
			pos++
		}
	}

	p.ruleArena.reserve(p.full.nrule)
	p.edgeArena.reserve(p.full.nbuild)
	p.poolArena.reserve(p.full.npool)
	p.bindingArena.reserve(p.full.nrulevar + p.full.nbuildvar)

	p.scope.rules = newRuleMap(p.full.nrule)
	p.scope.bindings = newShardBindings(p.full.nvar)
	p.scope.parent = p.parent

	if log.V(1) {
		clog.Infof(ctx, "alloc rule=%d edge=%d pool=%d var=%d binding=%d+%d", p.full.nrule, p.full.nbuild, p.full.npool, p.full.nvar, p.full.nrulevar, p.full.nbuildvar)
	}

	for i := range p.chunks {
		ch := &p.chunks[i]
		ch.nodemap = p.state.nodeMap.localNodeMap(ch.nbuild) // estimates # of nodes

		ch.ruleArena = p.ruleArena.chunk(ch.nrule)
		ch.edgeArena = p.edgeArena.chunk(ch.nbuild)
		ch.poolArena = p.poolArena.chunk(ch.npool)
		ch.bindingArena = p.bindingArena.chunk(ch.nrulevar + ch.nbuildvar)

		// estimates number of outputs/inputs/validations
		ch.outPaths = make([]evalString, 0, (ch.end-ch.start)/256)
		ch.inPaths = make([]evalString, 0, (ch.end-ch.start)/256)
		ch.validationPaths = make([]evalString, 0, 4)
		ch.edgePathSlab = newSlab[*Node](ch.nbuild)

		if log.V(2) {
			clog.Infof(ctx, "chunk#%d edge:%d", i, ch.edgeArena.len())
		}
	}
}

// setup prepares binding scopes (var, pool, rule).
func (p *fileParser) setup(ctx context.Context) error {
	defer trace.StartRegion(ctx, "ninja.setup").End()
	var eg errgroup.Group
	if p.full.ninclude > 0 {
		eg.SetLimit(1)
	}
	for i := range p.chunks {
		ch := &p.chunks[i]
		eg.Go(func() error {
			p.sema <- struct{}{}
			defer func() { <-p.sema }()

			return ch.setupInChunk(ctx, p.state, &p.scope)
		})
		if p.full.ninclude > 0 {
			pos := ch.statements[len(ch.statements)-1].pos
			if i < len(p.chunks) && p.chunks[i+1].statements[0].pos < pos {
				nch := &p.chunks[i+1]
				for j := range nch.statements {
					nch.statements[j].pos = pos + 1
					pos++
				}
			}
		}
	}
	return eg.Wait()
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

			return ch.buildGraphInChunk(ctx, p.state, &p.fileState, &p.scope)
		})
		for j := range ch.includes {
			inc := ch.includes[j]
			for k := range inc {
				ich := &inc[k]
				eg.Go(func() error {
					p.sema <- struct{}{}
					defer func() { <-p.sema }()

					return ich.buildGraphInChunk(ctx, p.state, &p.fileState, &p.scope)
				})
			}
		}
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
	p.chunks = nil
	return nil
}

// statement is a statement in ninja file.
type statement struct {
	pos int // statement position in a file
	t   statementType
	s   int // start position
	v   int // position after keyword, or '='
	e   int // end position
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

// isStatement checks buf[i:] is a statement for name, and
// returns position after name if so.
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

// chunk is a chunk in a file.
// a statement and its bindings won't across chunk boundary.
type chunk struct {
	buf        []byte // buffer for whole file.
	start, end int    // this chunk sees buf[start:end]

	statements []statement
	includes   [][]chunk

	nodemap *localNodeMap

	ruleArena    arena[rule]
	edgeArena    arena[Edge]
	poolArena    arena[Pool]
	bindingArena arena[binding]
	edgePathSlab slab[*Node]

	// temp slices for path parsing.
	outPaths        []evalString
	inPaths         []evalString
	validationPaths []evalString

	nvar              int
	nrule, nrulevar   int
	nbuild, nbuildvar int
	npool, npoolvar   int
	ndefault          int
	ninclude          int
	nsubninja         int
	ncomment          int
}

// splitIntoChunks splits buf into chunks.
func splitIntoChunks(ctx context.Context, buf []byte) []chunk {
	defer trace.StartRegion(ctx, "ninja.split").End()
	chunkCount := runtime.NumCPU()
	chunkSize := max(1024*1024, len(buf)/chunkCount+1)

	chunks := make([]chunk, 0, chunkCount)
	start := 0
	for start < len(buf) {
		next := min(start+chunkSize, len(buf))
		next = nextChunk(buf, next)
		if log.V(3) {
			clog.Infof(ctx, "chunk %d..%d", start, next)
		}
		chunks = append(chunks, chunk{
			buf:   buf,
			start: start,
			end:   next,
		})
		start = next
	}
	return chunks
}

// nextChunk finds next chunk boundary in buf[i:].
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
func (ch *chunk) parseChunk(ctx context.Context) error {
	t := time.Now()
	buf := ch.buf
	var lastStatement statementType
	nlines := bytes.Count(buf[ch.start:ch.end], []byte{'\n'})
	ch.statements = make([]statement, 0, nlines)
loop:
	for i := ch.start; i < len(buf) && i < ch.end; {
		switch buf[i] {
		case '\n', '\r':
			// empty line
			i++
			continue
		case '#':
			// comment line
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
				j := skipSpaces(buf[i:e], 0, whitespaceChar)
				if j == len(buf[i:e]) || buf[i+j] == '#' {
					// ignore empty line or comment line.
					i = e
					continue
				}
				return fmt.Errorf("line:%d: wrong var binding? %q", lineno(buf, i), buf[i:e])
			}
			ch.statements = append(ch.statements, statement{
				t: st,
				s: i,
				v: i + v,
				e: e,
			})
			i = e
			ch.nvar++
			continue

		case 'b':
			v, ok := isStatement(buf, i, []byte("build"))
			if ok {
				e := findNextLine(buf, i)
				ch.statements = append(ch.statements, statement{
					t: statementBuild,
					s: i,
					v: v,
					e: e,
				})
				i = e
				lastStatement = statementBuild
				ch.nbuild++
				continue
			}
		case 'd':
			v, ok := isStatement(buf, i, []byte("default"))
			if ok {
				e := findNextLine(buf, i)
				ch.statements = append(ch.statements, statement{
					t: statementDefault,
					s: i,
					v: v,
					e: e,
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
					t: statementInclude,
					s: i,
					v: v,
					e: e,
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
					t: statementPool,
					s: i,
					v: v,
					e: e,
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
					t: statementRule,
					s: i,
					v: v,
					e: e,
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
					t: statementSubninja,
					s: i,
					v: v,
					e: e,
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
		ch.statements = append(ch.statements, statement{
			t: statementVarDecl,
			s: i,
			v: i + v,
			e: e,
		})
		i = e
		lastStatement = statementVarDecl
		ch.nvar++
	}

	if log.V(1) {
		clog.Infof(ctx, "scan var:%d rule:%d+%d build:%d+%d pool:%d+%d default:%d include:%d subninja:%d comment:%d: %s",
			ch.nvar, ch.nrule, ch.nrulevar,
			ch.nbuild, ch.nbuildvar,
			ch.npool, ch.npoolvar,
			ch.ndefault, ch.ninclude, ch.nsubninja, ch.ncomment,
			time.Since(t))
	}
	return nil
}

// skipStatement skips statement same as t from i.
func (ch *chunk) skipStatement(i int, t statementType) int {
	for ; i < len(ch.statements); i++ {
		ist := ch.statements[i]
		if ist.t != t {
			break
		}
	}
	return i
}

// countStatements counts number of statements that are same as t from i.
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

// setupInChunk processes var declarations / pool / rule.
func (ch *chunk) setupInChunk(ctx context.Context, state *State, scope *scope) error {
	var buf bytes.Buffer
	var err error
	for i := 0; i < len(ch.statements); {
		st := ch.statements[i]
		switch st.t {
		case statementVarDecl:
			err = ch.parseVarBinding(ctx, i, scope)
			if err != nil {
				return err
			}
			i++
			continue

		case statementPool:
			i, err = ch.parsePool(ctx, i, &buf, state, scope, ch.poolArena.new())
			if err != nil {
				return err
			}
			continue

		case statementRule:
			i, err = ch.parseRule(ctx, i, scope, ch.ruleArena.new())
			if err != nil {
				return err
			}
			continue

		case statementBuild:
			// parse build later concurrently
			i = ch.skipStatement(i+1, statementBuildVar)
			continue

		case statementDefault:
			i++
			continue
		case statementInclude:
			include, err := ch.parseInclude(ctx, i, &buf, scope)
			if err != nil {
				return err
			}
			fp := &fileParser{
				state:  state,
				parent: scope.parent,
				scope:  *scope,
				sema:   make(chan struct{}, 1),
			}
			state.filenames = append(state.filenames, include)
			fp.buf, err = fp.readFile(ctx, include)
			if err != nil {
				return err
			}
			fp.chunks = splitIntoChunks(ctx, fp.buf)
			err = fp.parseChunks(ctx)
			if err != nil {
				return err
			}
			fp.alloc(ctx)
			err = fp.setup(ctx)
			if err != nil {
				return err
			}
			ch.includeChunks(ctx, i, fp.chunks)
			i++
			continue
		case statementSubninja:
			i++
			continue
		default:
			return fmt.Errorf("line:%d bad statement? %s %q", lineno(ch.buf, st.s), st.t, ch.buf[st.s:st.e])
		}
	}
	return nil
}

func (ch *chunk) includeChunks(ctx context.Context, i int, chunks []chunk) {
	st := ch.statements[i]
	pos := st.pos + 1
	for i := range chunks {
		cch := &chunks[i]
		for j := range cch.statements {
			ch.statements[j].pos = pos
			pos++
		}
	}
	ch.includes = append(ch.includes, chunks)
	for i = i + 1; i < len(ch.statements); i++ {
		ch.statements[i].pos = pos
		pos++
	}
}

// buildGraphInChunk parses build statements and rule bindings in chunk.
func (ch *chunk) buildGraphInChunk(ctx context.Context, state *State, fileState *fileState, scope *scope) error {
	if log.V(2) {
		clog.Infof(ctx, "buildGraphInChunk statements=%d", len(ch.statements))
	}
	var buf bytes.Buffer
	buf.Grow(4096)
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
			i = ch.skipStatement(i+1, statementRuleVar)
			continue

		case statementBuild:
			i, err = ch.parseBuild(ctx, i, &buf, state, scope)
			if err != nil {
				return fmt.Errorf("line:%d failed to parse edge: %q: %w", lineno(ch.buf, st.s), ch.buf[st.s:st.e], err)
			}
			continue

		case statementDefault:
			// TODO: after build graph and fail if target not found?
			nodes, err := ch.parseDefault(ctx, i, &buf, scope)
			if err != nil {
				return err
			}
			fileState.addDefaults(nodes)
			i++
			continue
		case statementInclude:
			i++
			continue
		case statementSubninja:
			subninja, err := ch.parseSubninja(ctx, i, &buf, scope)
			if err != nil {
				return err
			}
			fileState.addSubninja(subninja)
			i++
			continue
		default:
			return fmt.Errorf("line:%d bad statement? %s %q", lineno(ch.buf, st.s), st.t, ch.buf[st.s:st.e])
		}
	}
	return nil
}

// parseName parses name for variable etc in buf[s:e].
func (ch *chunk) parseName(s, e int) ([]byte, error) {
	name := ch.buf[s:e]
	name = bytes.TrimSpace(name)
	// need to validate?
	return name, nil
}

// parseBuild parses build statement at statements[i].
func (ch *chunk) parseBuild(ctx context.Context, i int, buf *bytes.Buffer, state *State, scope *scope) (int, error) {
	st := ch.statements[i]
	edge := ch.edgeArena.new()
	edge.scope = scope

	outs := ch.outPaths[:0]
	pp := newPathParser(ch.buf[st.v:st.e])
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
		return 0, fmt.Errorf("expected output path")
	}
	ch.outPaths = outs

	if !pp.colon() {
		return 0, fmt.Errorf("expected ':'")
	}
	ruleName, err := pp.ident()
	if err != nil {
		return 0, fmt.Errorf("expect rule: %w", err)
	}
	rule, ok := scope.lookupRule(ruleName)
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

	i++
	n := ch.countStatement(i, statementBuildVar)
	edge.env.set(ch.buf, ch.statements[i:i+n])
	i += n
	edge.pos = ch.statements[i-1].pos + 1
	poolName, ok := edge.rawBinding([]byte("pool"))
	if ok && len(poolName) > 0 {
		pool, ok := state.lookupPool(poolName)
		if !ok {
			return 0, fmt.Errorf("unknown pool name %q", poolName)
		}
		edge.pool = pool
	} else {
		edge.pool = defaultPool
	}
	edge.outputs = ch.edgePathSlab.slice(len(outs))[:0]
	for i := range outs {
		n, err := ch.targetNode(ctx, &edge.env, buf, outs[i])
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
	for i := range ins {
		n, err := ch.targetNode(ctx, &edge.env, buf, ins[i])
		if err != nil {
			return 0, err
		}
		edge.inputs = append(edge.inputs, n)
		n.nouts.Add(1)
		// link out edge later
	}
	edge.implicitDeps = implicit
	edge.orderOnlyDeps = orderOnly

	for i := range validations {
		n, err := ch.targetNode(ctx, &edge.env, buf, validations[i])
		if err != nil {
			return 0, err
		}
		edge.validations = append(edge.validations, n)
		n.nvalidations.Add(1)
	}
	return i, nil
}

// targetNode returns a node identified by target.
func (ch *chunk) targetNode(ctx context.Context, env evalEnv, buf *bytes.Buffer, target evalString) (*Node, error) {
	t, err := evaluate(env, buf, target)
	if err != nil {
		return nil, fmt.Errorf("evaluate %q: %w", target.v, err)
	}
	t = bytes.TrimPrefix(t, []byte("./"))
	return ch.nodemap.node(t), nil
}

// parseVarBinding parses a binding statements[i] and sets it in env.
func (ch *chunk) parseVarBinding(ctx context.Context, i int, env evalSetEnv) error {
	st := ch.statements[i]
	name, err := ch.parseName(st.s, st.v)
	if err != nil {
		return fmt.Errorf("line:%d invalid var name: %q: %w", lineno(ch.buf, st.s), ch.buf[st.s:st.e], err)
	}
	val, err := parseEvalString(ctx, ch.buf[st.v+1:st.e])
	if err != nil {
		return fmt.Errorf("line:%d invalid var value: %q: %w", lineno(ch.buf, st.s), val.v, err)
	}
	val.pos = st.pos
	env.setVar(name, val)
	return nil
}

// parsePool parses pool statement at statements[i].
func (ch *chunk) parsePool(ctx context.Context, i int, buf *bytes.Buffer, state *State, scope *scope, pool *Pool) (int, error) {
	st := ch.statements[i]
	name, err := ch.parseName(st.v, st.e)
	if err != nil {
		return 0, fmt.Errorf("line:%d invalid pool name %q: %w", lineno(ch.buf, st.s), ch.buf[st.v:st.e], err)
	}
	sc := &bindingScope{}
	i++
	n := ch.countStatement(i, statementPoolVar)
	sc.set(ch.buf, ch.statements[i:i+n])
	i += n
	v, ok := sc.lookupVar(ch.statements[i].pos, []byte("depth"))
	if !ok {
		return 0, fmt.Errorf("line:%d expect 'depth=' line", lineno(ch.buf, st.s))
	}
	value, err := evaluate(scope, buf, v)
	if err != nil {
		return 0, fmt.Errorf("line:%d invalid pool depth %q: %w", lineno(ch.buf, st.s), v.v, err)
	}
	depth, err := strconv.Atoi(string(value))
	if err != nil || depth < 0 {
		return 0, fmt.Errorf("line:%d invalid pool depth %q: %w", lineno(ch.buf, st.s), value, err)
	}
	pool.name = string(name)
	pool.depth = depth
	state.addPool(pool)
	return i, nil
}

// parseRule parses rules from statements[i:].
func (ch *chunk) parseRule(ctx context.Context, i int, scope *scope, rule *rule) (int, error) {
	st := ch.statements[i]
	s, err := ch.parseName(st.v, st.e)
	if err != nil {
		return 0, fmt.Errorf("line:%d invalid rule name %q: %w", lineno(ch.buf, st.s), ch.buf[st.v:st.e], err)
	}
	name := string(s)
	if log.V(3) {
		clog.Infof(ctx, "rule %q", name)
	}
	rule.name = name
	err = scope.setRule(rule)
	if err != nil {
		return 0, fmt.Errorf("line:%d failed to set rule %q: %w", lineno(ch.buf, st.s), name, err)
	}
	rule.bindings = ch.bindingArena.slice(ch.countStatement(i+1, statementRuleVar))[:0]
	i, err = ch.parseRuleBindings(ctx, i+1, rule)
	if err != nil {
		return 0, err
	}
	return i, nil
}

// parseRuleBindings parses binding vars from statements[i:] and sets them in env.
func (ch *chunk) parseRuleBindings(ctx context.Context, i int, env evalSetEnv) (int, error) {
	for ; i < len(ch.statements); i++ {
		st := ch.statements[i]
		if st.t != statementRuleVar {
			break
		}
		err := ch.parseVarBinding(ctx, i, env)
		if err != nil {
			return i, err
		}
	}
	return i, nil
}

// parseDefault parses default statement at statements[i].
func (ch *chunk) parseDefault(ctx context.Context, i int, buf *bytes.Buffer, scope *scope) ([]*Node, error) {
	st := ch.statements[i]
	pp := newPathParser(ch.buf[st.v:st.e])
	paths, _, err := pp.pathList(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("line:%d bad default %w", lineno(ch.buf, st.s), err)
	}
	var nodes []*Node
	for i := range paths {
		n, err := ch.targetNode(ctx, scope, buf, paths[i])
		if err != nil {
			return nil, fmt.Errorf("line:%d bad default evaluate %q: %w", lineno(ch.buf, st.s), paths[i].v, err)
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

// parseInclude parses include statement at statements[i].
func (ch *chunk) parseInclude(ctx context.Context, i int, buf *bytes.Buffer, scope *scope) (string, error) {
	st := ch.statements[i]
	pp := newPathParser(ch.buf[st.v:st.e])
	paths, _, err := pp.pathList(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("line:%d bad include %w", lineno(ch.buf, st.s), err)
	}
	if len(paths) != 1 {
		return "", fmt.Errorf("line:%d bad include paths=%d", lineno(ch.buf, st.s), len(paths))
	}
	include, err := evaluate(scope, buf, paths[0])
	if err != nil {
		return "", fmt.Errorf("line:%d bad include evaluate %q: %w", lineno(ch.buf, st.s), paths[0].v, err)
	}
	include = bytes.TrimPrefix(include, []byte("./"))
	return string(include), nil
}

// parseSubninja parses subninja statement at statements[i].
func (ch *chunk) parseSubninja(ctx context.Context, i int, buf *bytes.Buffer, scope *scope) (string, error) {
	st := ch.statements[i]
	pp := newPathParser(ch.buf[st.v:st.e])
	paths, _, err := pp.pathList(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("line:%d bad subninja %w", lineno(ch.buf, st.s), err)
	}
	if len(paths) != 1 {
		return "", fmt.Errorf("line:%d bad subninja paths=%d", lineno(ch.buf, st.s), len(paths))
	}
	subninja, err := evaluate(scope, buf, paths[0])
	if err != nil {
		return "", fmt.Errorf("line:%d bad subninja evaluate %q: %w", lineno(ch.buf, st.s), paths[0].v, err)
	}
	subninja = bytes.TrimPrefix(subninja, []byte("./"))
	return string(subninja), nil
}

func lineno(buf []byte, i int) int {
	n := bytes.Count(buf[:i], []byte{'\n'})
	return n + 1
}
