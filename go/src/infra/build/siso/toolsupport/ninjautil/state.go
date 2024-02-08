// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	log "github.com/golang/glog"
	_ "modernc.org/sqlite"

	"infra/build/siso/o11y/clog"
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
	dbName string
	db     *sql.DB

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
func NewState(dbName string, bindings map[string]string) *State {
	if bindings == nil {
		bindings = make(map[string]string)
	}
	return &State{
		dbName: dbName,
		bindings: []bindingEnv{
			{bindings: bindings}, // root bindings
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

func (s *State) check(ctx context.Context, fname string) error {
	if s.dbName == "" {
		return errors.New("db is not configured")
	}
	fi, err := os.Stat(fname)
	if err != nil {
		return err
	}
	fi2, err := os.Stat(s.dbName)
	if err != nil {
		return err
	}
	if fi.ModTime().After(fi2.ModTime()) {
		// build.ninja has been modified after db.
		return fmt.Errorf("db is stale %s=%v %s=%v", fname, fi.ModTime(), s.dbName, fi2.ModTime())
	}
	return s.load(ctx)
}

func (s *State) load(ctx context.Context) (finalErr error) {
	if s.dbName == "" {
		clog.Infof(ctx, "db mode is off")
		return nil
	}
	_, err := os.Stat(s.dbName)
	if err != nil {
		clog.Warningf(ctx, "db not available: %v", err)
		return err
	}
	s.db, err = sql.Open("sqlite", s.dbName+"?query_only=true")
	if err != nil {
		return err
	}
	state := &State{
		paths: make(map[string]NodeID),
	}
	defer func() {
		if finalErr == nil {
			s.bindings = state.bindings
			s.paths = state.paths
			s.nodes = state.nodes
			s.defaults = state.defaults
			s.edges = state.edges
			s.rules = state.rules
			s.pools = state.pools
			return
		}
		err := s.db.Close()
		if err != nil {
			clog.Warningf(ctx, "close db: %v", err)
		}
		s.db = nil
	}()
	var n int
	row := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM bindingEnvs;`)
	err = row.Scan(&n)
	if err != nil {
		return fmt.Errorf("failed to get count of bindingEnvs: %w", err)
	}
	clog.Infof(ctx, "bindingEnvs %d", n)
	state.bindings = make([]bindingEnv, n)
	copy(state.bindings, s.bindings)

	row = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes;`)
	err = row.Scan(&n)
	if err != nil {
		return fmt.Errorf("failed to get count of nodes: %w", err)
	}
	clog.Infof(ctx, "nodes %d", n)
	state.nodes = make([]Node, n)
	copy(state.nodes, s.nodes)

	s.loadDefaults(state)

	row = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM rules;`)
	err = row.Scan(&n)
	if err != nil {
		return fmt.Errorf("failed to get count of rules: %w", err)
	}
	clog.Infof(ctx, "rules %d", n)
	state.rules = make([]rule, n)
	copy(state.rules, s.rules)

	row = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pools;`)
	err = row.Scan(&n)
	if err != nil {
		return fmt.Errorf("failed to get count of pools: %w", err)
	}
	clog.Infof(ctx, "pools %d", n)
	state.pools = make([]pool, n)
	copy(state.pools, s.pools)

	row = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM edges;`)
	err = row.Scan(&n)
	if err != nil {
		return fmt.Errorf("failed to get count of edges: %w", err)
	}
	clog.Infof(ctx, "edges %d", n)
	state.edges = make([]edge, n)
	copy(state.edges, s.edges)

	// full data

	started := time.Now()
	s.loadBindingEnvs(state)
	s.loadNodes(state)
	s.loadRules(state)
	s.loadPools(state)
	s.loadEdges(state)
	clog.Infof(ctx, "load full %s", time.Since(started))
	err = s.db.Close()
	s.db = nil
	return err
}

//go:embed state.schema
var schema string

func (s *State) save(ctx context.Context) (finalErr error) {
	if s.dbName == "" {
		return nil
	}
	err := os.Remove(s.dbName)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	db, err := sql.Open("sqlite", s.dbName)
	if err != nil {
		return err
	}
	defer func() {
		err := db.Close()
		if finalErr == nil && err != nil {
			finalErr = err
		}
	}()
	_, err = db.ExecContext(ctx, `
PRAGMA synchronous = OFF;
PRAGMA journal_mode = MEMORY;
`)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, schema)
	if err != nil {
		return err
	}
	for _, f := range []func(context.Context, *sql.Tx) error{
		s.saveBindingEnvs,
		s.saveNodes,
		s.saveDefaults,
		s.saveRules,
		s.savePools,
		s.saveEdges,
	} {
		err = f(ctx, tx)
		if err != nil {
			return err
		}
	}
	clog.Infof(ctx, "commit")
	started := time.Now()
	err = tx.Commit()
	clog.Infof(ctx, "commit in %s: %v", time.Since(started), err)
	return err
}

func stmtClose(stmt *sql.Stmt, errp *error) {
	err := stmt.Close()
	if *errp == nil {
		*errp = err
	}
}

func (s *State) saveBindingEnvs(ctx context.Context, tx *sql.Tx) (finalErr error) {
	clog.Infof(ctx, "save bindingEnvs")
	started := time.Now()
	rows := 0
	defer func() {
		clog.Infof(ctx, "save bindings %d %d in %s: %v", len(s.bindings), rows, time.Since(started), finalErr)
	}()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO bindingEnvs (id, parent) VALUES (?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(stmt, &finalErr)
	bstmt, err := tx.PrepareContext(ctx, `INSERT INTO bindings (id, key, value) VALUES (?, ?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(bstmt, &finalErr)
	for i, benv := range s.bindings {
		rows++
		_, err = stmt.ExecContext(ctx, i, benv.parent)
		if err != nil {
			return err
		}
		for k, v := range benv.bindings {
			rows++
			_, err = bstmt.ExecContext(ctx, i, k, v)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *State) loadBindingEnv(env bindingID) {
	if s.bindings[env].bindings != nil {
		return
	}
	row := s.db.QueryRow(`SELECT parent FROM bindingEnvs WHERE id = ?;`, env)
	var parent int
	err := row.Scan(&parent)
	if err != nil {
		log.Fatalf("failed to find bindingEnvs[%d]: %v", env, err)
	}
	s.bindings[env].parent = bindingID(parent)
	s.bindings[env].bindings = make(map[string]string)
	rows, err := s.db.Query(`SELECT key, value FROM bindings WHERE id = ?;`, env)
	if err != nil {
		log.Fatalf("failed to get bindings for %d: %v", env, err)
	}
	for rows.Next() {
		var key, value string
		err = rows.Scan(&key, &value)
		if err != nil {
			log.Fatalf("failed to scan bindings for %d: %v", env, err)
		}
		s.bindings[env].bindings[key] = value
	}
	err = rows.Close()
	if err != nil {
		log.Fatalf("failed to load bindingsEnv[%d]: %v", env, err)
	}
}

func (s *State) loadBindingEnvs(state *State) {
	rows, err := s.db.Query(`SELECT id, parent FROM bindingEnvs;`)
	if err != nil {
		log.Fatalf("failed to load bindingEnvs: %v", err)
	}
	for rows.Next() {
		var id, parent int
		err = rows.Scan(&id, &parent)
		if err != nil {
			log.Fatalf("failed to scan bindingEnvs: %v", err)
		}
		state.bindings[id].parent = bindingID(parent)
		state.bindings[id].bindings = make(map[string]string)
	}
	err = rows.Close()
	if err != nil {
		log.Fatalf("failed to load bindingEnvs: %v", err)
	}

	rows, err = s.db.Query(`SELECT id, key, value FROM bindings;`)
	if err != nil {
		log.Fatalf("failed to load bindings: %v", err)
	}
	for rows.Next() {
		var id int
		var key, value string
		err = rows.Scan(&id, &key, &value)
		if err != nil {
			log.Fatalf("failed to scan bindings: %v", err)
		}
		state.bindings[id].bindings[key] = value
	}
	err = rows.Close()
	if err != nil {
		log.Fatalf("failed to load bindings: %v", err)
	}
}

func (s *State) saveNodes(ctx context.Context, tx *sql.Tx) (finalErr error) {
	clog.Infof(ctx, "save nodes")
	started := time.Now()
	defer func() { clog.Infof(ctx, "save nodes %d in %s: %v", len(s.paths), time.Since(started), finalErr) }()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO nodes (path, node, inEdge, outs) VALUES (?, ?, ?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(stmt, &finalErr)
	for path, nid := range s.paths {
		node := &s.nodes[nid]
		outs, err := json.Marshal(node.outs)
		if err != nil {
			return fmt.Errorf("json marshal outs of %s: %w", path, err)
		}
		_, err = stmt.ExecContext(ctx, path, nid, node.inEdge, outs)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *State) setNode(path string, nid NodeID, inEdge EdgeID, outs string) {
	s.nodes[nid].path = path
	s.nodes[nid].inEdge = inEdge
	var outEdges []int
	err := json.Unmarshal([]byte(outs), &outEdges)
	if err != nil {
		log.Fatalf("failed to parse outs %q of %s: %v", outs, path, err)
	}
	s.nodes[nid].outs = make([]EdgeID, 0, len(outEdges))
	for _, o := range outEdges {
		s.nodes[nid].outs = append(s.nodes[nid].outs, EdgeID(o))
	}
	s.paths[path] = nid
}

func (s *State) loadPath(path string) {
	n, ok := s.paths[path]
	if ok {
		return
	}
	if s.nodes[n].path != "" {
		return
	}
	row := s.db.QueryRow(`SELECT node, inEdge, outs FROM nodes WHERE path = ?;`, path)
	var nid, inEdge int
	var outs string
	err := row.Scan(&nid, &inEdge, &outs)
	if err != nil {
		log.Fatalf("failed to find node for %s: %v", path, err)
	}
	s.setNode(path, NodeID(nid), EdgeID(inEdge), outs)
}

func (s *State) loadNode(nid NodeID) {
	if s.nodes[nid].path != "" {
		return
	}
	row := s.db.QueryRow(`SELECT path, inEdge, outs FROM nodes WHERE node = ?;`, nid)
	var path, outs string
	var inEdge int
	err := row.Scan(&path, &inEdge, &outs)
	if err != nil {
		log.Fatalf("failed to find node for %d: %v", nid, err)
	}
	s.setNode(path, nid, EdgeID(inEdge), outs)
}

func (s *State) loadNodes(state *State) {
	rows, err := s.db.Query(`SELECT path, node, inEdge, outs FROM nodes;`)
	if err != nil {
		log.Fatalf("failed to load nodes: %v", err)
	}
	for rows.Next() {
		var path string
		var node, inEdge int
		var outs string
		err = rows.Scan(&path, &node, &inEdge, &outs)
		if err != nil {
			log.Fatalf("failed to scan nodes: %v", err)
		}
		state.setNode(path, NodeID(node), EdgeID(inEdge), outs)
	}
	err = rows.Close()
	if err != nil {
		log.Fatalf("failed to load nodes: %v", err)
	}
}

func (s *State) saveDefaults(ctx context.Context, tx *sql.Tx) (finalErr error) {
	clog.Infof(ctx, "save defaults")
	started := time.Now()
	defer func() { clog.Infof(ctx, "save defaults %d in %s: %v", len(s.defaults), time.Since(started), finalErr) }()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO defaults (node, idx) VALUES (?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(stmt, &finalErr)
	for i, nid := range s.defaults {
		_, err = stmt.ExecContext(ctx, nid, i)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *State) loadDefaults(state *State) {
	rows, err := s.db.Query(`SELECT node FROM defaults ORDER BY idx;`)
	if err != nil {
		log.Fatalf("failed to query defaults: %w", err)
	}
	for rows.Next() {
		var node int
		err = rows.Scan(&node)
		if err != nil {
			log.Fatalf("failed to scan defaults: %w", err)
		}
		state.defaults = append(state.defaults, NodeID(node))
	}
	err = rows.Close()
	if err != nil {
		log.Fatalf("failed to close defaults: %w", err)
	}
}

func (s *State) saveRules(ctx context.Context, tx *sql.Tx) (finalErr error) {
	clog.Infof(ctx, "save rules")
	started := time.Now()
	rows := 0
	defer func() {
		clog.Infof(ctx, "save rules %d %d in %s: %v", len(s.rules), rows, time.Since(started), finalErr)
	}()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO rules (id, name) VALUES (?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(stmt, &finalErr)

	bstmt, err := tx.PrepareContext(ctx, `INSERT INTO ruleBindings (rule, key, value) VALUES (?, ?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(bstmt, &finalErr)
	for i, rule := range s.rules {
		rows++
		_, err = stmt.ExecContext(ctx, i, rule.name)
		if err != nil {
			return err
		}
		for k, v := range rule.bindings {
			rows++
			_, err = bstmt.ExecContext(ctx, i, k, v.RawString())
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *State) loadRule(rule ruleID) {
	if s.rules[rule].name != "" {
		return
	}
	row := s.db.QueryRow(`SELECT name FROM rules WHERE id = ?;`, rule)
	var name string
	err := row.Scan(&name)
	if err != nil {
		log.Fatalf("failed to load rule %d: %v", rule, err)
	}
	s.rules[rule].name = name
	rows, err := s.db.Query(`SELECT key, value FROM ruleBindings WHERE rule = ?;`, rule)
	if err != nil {
		log.Fatalf("failed to load rule binding #%d %s: %v", rule, name, err)
	}
	s.rules[rule].bindings = make(map[string]EvalString)
	for rows.Next() {
		var key, value string
		err := rows.Scan(&key, &value)
		if err != nil {
			log.Fatalf("failed to scan rule binding #%d %s: %v", rule, name, err)
		}
		v, err := parseEvalString(value)
		if err != nil {
			log.Fatalf("failed to parse eval string #%d %s.%s=%q: %v", rule, name, key, value, err)
		}
		s.rules[rule].bindings[key] = v
	}
	err = rows.Close()
	if err != nil {
		log.Fatalf("failed to load rule %#d %s: %v", rule, name, err)
	}
}

func (s *State) loadRules(state *State) {
	rows, err := s.db.Query(`SELECT id, name FROM rules;`)
	if err != nil {
		log.Fatalf("failed to load rules: %v", err)
	}
	for rows.Next() {
		var id int
		var name string
		err = rows.Scan(&id, &name)
		if err != nil {
			log.Fatalf("failed to scan rules: %v", err)
		}
		state.rules[id].name = name
		state.rules[id].bindings = make(map[string]EvalString)
	}
	err = rows.Close()
	if err != nil {
		log.Fatalf("failed to load rules: %v", err)
	}

	rows, err = s.db.Query(`SELECT rule, key, value FROM ruleBindings;`)
	if err != nil {
		log.Fatalf("failed to load ruleBindings: %v", err)
	}
	for rows.Next() {
		var rule int
		var key, value string
		err = rows.Scan(&rule, &key, &value)
		if err != nil {
			log.Fatalf("failed to scan ruleBindings: %v", err)
		}
		v, err := parseEvalString(value)
		if err != nil {
			log.Fatalf("failed to parse eval string #%d %s=%q: %v", rule, key, value, err)
		}
		state.rules[rule].bindings[key] = v
	}
	err = rows.Close()
	if err != nil {
		log.Fatalf("failed to load rulesBindings: %v", err)
	}
}

func (s *State) savePools(ctx context.Context, tx *sql.Tx) (finalErr error) {
	clog.Infof(ctx, "save pools")
	started := time.Now()
	defer func() { clog.Infof(ctx, "save pools %d in %s: %v", len(s.pools), time.Since(started), finalErr) }()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO pools (id, name, depth) VALUES (?, ?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(stmt, &finalErr)
	for i, pool := range s.pools {
		_, err = stmt.ExecContext(ctx, i, pool.name, pool.depth)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *State) loadPool(pool poolID) {
	switch pool {
	case defaultPoolID, consolePoolID:
		return
	}
	if s.pools[pool].name != "" {
		return
	}
	row := s.db.QueryRow(`SELECT name, depth FROM pools WHERE id = ?;`, pool)
	var name string
	var depth int
	err := row.Scan(&name, &depth)
	if err != nil {
		log.Fatalf("failed to load pool %d: %v", pool, err)
	}
	s.pools[pool].name = name
	s.pools[pool].depth = depth
}

func (s *State) loadPools(state *State) {
	rows, err := s.db.Query(`SELECT id, name, depth FROM pools;`)
	if err != nil {
		log.Fatalf("failed to load pools: %v", err)
	}
	for rows.Next() {
		var pid, depth int
		var name string
		err = rows.Scan(&pid, &name, &depth)
		if err != nil {
			log.Fatalf("failed to scan pools: %v", err)
		}
		state.pools[pid].name = name
		state.pools[pid].depth = depth
	}
	err = rows.Close()
	if err != nil {
		log.Fatalf("failed to load pools: %v", err)
	}
}

func (s *State) saveEdges(ctx context.Context, tx *sql.Tx) (finalErr error) {
	clog.Infof(ctx, "save edges")
	started := time.Now()
	defer func() {
		clog.Infof(ctx, "save edges %d in %s: %v", len(s.edges), time.Since(started), finalErr)
	}()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO edges (id, rule, pool, env, inputs, outputs, implicitDeps, orderOnlyDeps, implicitOuts) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(stmt, &finalErr)

	for eid, edge := range s.edges {
		inputs, err := json.Marshal(edge.inputs)
		if err != nil {
			return fmt.Errorf("json marshal inputs for edge#%d: %w", eid, err)
		}
		outputs, err := json.Marshal(edge.outputs)
		if err != nil {
			return fmt.Errorf("json marshal outputs for edge#%d: %w", eid, err)
		}
		_, err = stmt.ExecContext(ctx, eid, edge.rule, edge.pool, edge.env, inputs, outputs, edge.implicitDeps, edge.orderOnlyDeps, edge.implicitOuts)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *State) setEdge(eid EdgeID, rule ruleID, pool poolID, env bindingID, inputs, outputs string, implicitDeps, orderOnlyDeps, implicitOuts int) {
	toNodes := func(kind, s string) []NodeID {
		var v []int
		err := json.Unmarshal([]byte(s), &v)
		if err != nil {
			log.Fatalf("failed to unmarshal edge #%d %s %q: %v", eid, kind, s, err)
		}
		nodes := make([]NodeID, 0, len(v))
		for _, i := range v {
			nodes = append(nodes, NodeID(i))
		}
		return nodes
	}
	e := &s.edges[eid]
	e.rule = rule
	e.pool = pool
	e.env = env
	e.inputs = toNodes("inputs", inputs)
	e.outputs = toNodes("outputs", outputs)
	e.implicitDeps = implicitDeps
	e.orderOnlyDeps = orderOnlyDeps
	e.implicitOuts = implicitOuts
}

func (s *State) loadEdge(eid EdgeID) {
	if len(s.edges[eid].inputs) > 0 || len(s.edges[eid].outputs) > 0 {
		return
	}
	row := s.db.QueryRow(`SELECT rule, pool, env, inputs, outputs, implicitDeps, orderOnlyDeps, implicitOuts FROM edges WHERE id = ?;`, eid)
	var rule, pool, env int
	var inputs, outputs string
	var implicitDeps, orderOnlyDeps, implicitOuts int
	err := row.Scan(&rule, &pool, &env, &inputs, &outputs, &implicitDeps, &orderOnlyDeps, &implicitOuts)
	if err != nil {
		log.Fatalf("failed to load edge #%d: %v", eid, err)
	}
	s.setEdge(eid, ruleID(rule), poolID(pool), bindingID(env), inputs, outputs, implicitDeps, orderOnlyDeps, implicitOuts)
}

func (s *State) loadEdges(state *State) {
	rows, err := s.db.Query(`SELECT id, rule, pool, env, inputs, outputs, implicitDeps, orderOnlyDeps, implicitOuts FROM edges;`)
	if err != nil {
		log.Fatalf("failed to load edges: %v", err)
	}
	for rows.Next() {
		var id, rule, pool, env int
		var inputs, outputs string
		var implicitDeps, orderOnlyDeps, implicitOuts int
		err = rows.Scan(&id, &rule, &pool, &env, &inputs, &outputs, &implicitDeps, &orderOnlyDeps, &implicitOuts)
		if err != nil {
			log.Fatalf("failed to scan edges: %v", err)
		}
		state.setEdge(EdgeID(id), ruleID(rule), poolID(pool), bindingID(env), inputs, outputs, implicitDeps, orderOnlyDeps, implicitOuts)
	}
	err = rows.Close()
	if err != nil {
		log.Fatalf("failed to load edges: %v", err)
	}
}

func (s *State) getBindingEnv(env bindingID) *BindingEnv {
	return &BindingEnv{
		id:    env,
		state: s,
	}
}

func (s *State) lookupBindingEnv(env bindingID) *bindingEnv {
	if s.db != nil {
		s.loadBindingEnv(env)
	}
	return &s.bindings[env]
}

// LookupNode returns a node.
func (s *State) LookupNode(path string) (NodeID, bool) {
	if s.db != nil {
		s.loadPath(path)
	}
	n, ok := s.paths[path]
	return n, ok
}

func (s *State) Node(node NodeID) *Node {
	if s.db != nil {
		s.loadNode(node)
	}
	return &s.nodes[node]
}

// DefaultNodes returns default nodes.
func (s *State) DefaultNodes() ([]NodeID, error) {
	return s.defaults, nil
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
	if s.db != nil {
		s.loadEdge(edge)
	}
	e := &s.edges[edge]
	return &Edge{edge: e, state: s}
}

func (s *State) getRule(rule ruleID) *rule {
	if s.db != nil {
		s.loadRule(rule)
	}
	return &s.rules[rule]
}

func (s *State) getPool(pool poolID) *pool {
	if s.db != nil {
		s.loadPool(pool)
	}
	return &s.pools[pool]
}

// PoolDepths returns a map of pools
func (s *State) PoolDepths() map[string]int {
	if s.db != nil {
		s.loadPools(s)
	}
	m := make(map[string]int)
	for _, p := range s.pools {
		m[p.name] = p.depth
	}
	return m
}

// Filenames returns files parsed by the parser (e.g. build.ninja and its subninja etc.)
func (s *State) Filenames() []string {
	return s.filenames
}
