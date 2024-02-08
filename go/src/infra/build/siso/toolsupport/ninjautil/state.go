// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"infra/build/siso/o11y/clog"
	"io/fs"
	"os"
	"time"

	_ "modernc.org/sqlite"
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
		s.savePaths,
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

func (s *State) savePaths(ctx context.Context, tx *sql.Tx) (finalErr error) {
	clog.Infof(ctx, "save paths")
	started := time.Now()
	defer func() { clog.Infof(ctx, "save paths %d in %s: %v", len(s.paths), time.Since(started), finalErr) }()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO paths (path, node) VALUES (?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(stmt, &finalErr)
	for path, nid := range s.paths {
		_, err = stmt.ExecContext(ctx, path, nid)
		if err != nil {
			return err
		}
	}
	return nil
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

func (s *State) saveEdges(ctx context.Context, tx *sql.Tx) (finalErr error) {
	clog.Infof(ctx, "save edges")
	started := time.Now()
	rows := 0
	defer func() {
		clog.Infof(ctx, "save edges %d %d in %s: %v", len(s.edges), rows, time.Since(started), finalErr)
	}()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO edges (id, rule, pool, env, implicitDeps, orderOnlyDeps, implicitOuts) VALUES (?, ?, ?, ?, ?, ?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(stmt, &finalErr)

	istmt, err := tx.PrepareContext(ctx, `INSERT INTO edgeIns (edge, node, idx) VALUES (?, ?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(istmt, &finalErr)

	ostmt, err := tx.PrepareContext(ctx, `INSERT INTO edgeOuts (edge, node, idx) VALUES (?, ?, ?);`)
	if err != nil {
		return err
	}
	defer stmtClose(ostmt, &finalErr)

	for eid, edge := range s.edges {
		rows++
		_, err = stmt.ExecContext(ctx, eid, edge.rule, edge.pool, edge.env, edge.implicitDeps, edge.orderOnlyDeps, edge.implicitOuts)
		if err != nil {
			return err
		}
		for i, nid := range edge.inputs {
			rows++
			_, err = istmt.ExecContext(ctx, eid, nid, i)
			if err != nil {
				return err
			}
		}
		for i, nid := range edge.outputs {
			rows++
			_, err = ostmt.ExecContext(ctx, eid, nid, i)
			if err != nil {
				return err
			}
		}
	}
	return nil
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

// Filenames returns files parsed by the parser (e.g. build.ninja and its subninja etc.)
func (s *State) Filenames() []string {
	return s.filenames
}
