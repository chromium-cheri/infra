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
	"path/filepath"
	"strings"
	"time"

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

type StateDB struct {
	db    *sql.DB
	state *State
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

func (s *State) StateDB(ctx context.Context) (statedb *StateDB, finalErr error) {
	started := time.Now()
	defer func() {
		clog.Infof(ctx, "new statedb in %s", time.Since(started))
	}()
	db, err := sql.Open("sqlite", s.dbName+"?query_only=true")
	if err != nil {
		return nil, err
	}
	state := &State{
		paths: make(map[string]NodeID),
	}
	defer func() {
		if finalErr != nil {
			err := db.Close()
			if err != nil {
				clog.Warningf(ctx, "close db: %v", err)
			}
		}
	}()

	var n int
	row := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM bindingEnvs;`)
	err = row.Scan(&n)
	if err != nil {
		return nil, fmt.Errorf("failed to get count of bindingEnvs: %w", err)
	}
	clog.Infof(ctx, "bindingEnvs %d", n)
	state.bindings = make([]bindingEnv, n)
	copy(state.bindings, s.bindings)

	row = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes;`)
	err = row.Scan(&n)
	if err != nil {
		return nil, fmt.Errorf("failed to get count of nodes: %w", err)
	}
	clog.Infof(ctx, "nodes %d", n)
	state.nodes = make([]Node, n)
	copy(state.nodes, s.nodes)

	err = loadDefaults(db, state)
	if err != nil {
		return nil, err
	}

	row = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM rules;`)
	err = row.Scan(&n)
	if err != nil {
		return nil, fmt.Errorf("failed to get count of rules: %w", err)
	}
	clog.Infof(ctx, "rules %d", n)
	state.rules = make([]rule, n)
	copy(state.rules, s.rules)

	row = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pools;`)
	err = row.Scan(&n)
	if err != nil {
		return nil, fmt.Errorf("failed to get count of pools: %w", err)
	}
	clog.Infof(ctx, "pools %d", n)
	state.pools = make([]pool, n)
	copy(state.pools, s.pools)

	row = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM edges;`)
	err = row.Scan(&n)
	if err != nil {
		return nil, fmt.Errorf("failed to get count of edges: %w", err)
	}
	clog.Infof(ctx, "edges %d", n)
	state.edges = make([]edge, n)
	copy(state.edges, s.edges)

	return &StateDB{
		db:    db,
		state: state,
	}, nil
}

func (s *StateDB) LoadAll(ctx context.Context) error {
	started := time.Now()
	defer func() {
		clog.Infof(ctx, "statedb load all in %s", time.Since(started))
	}()
	for _, loader := range []struct {
		name string
		f    func(context.Context) error
	}{
		{"bindingEnvs", s.loadBindingEnvs},
		{"nodes", s.loadNodes},
		{"rules", s.loadRules},
		{"pools", s.loadPools},
		{"edges", s.loadEdges},
	} {
		started := time.Now()
		err := loader.f(ctx)
		if err != nil {
			clog.Warningf(ctx, "failed to load %s: %v", loader.name, err)
			return err
		}
		clog.Infof(ctx, "load %s in %s", loader.name, time.Since(started))
	}
	return nil
}

//go:embed state.schema
var schema string

func (s *State) save(ctx context.Context, fname string) (finalErr error) {
	if s.dbName == "" {
		return nil
	}
	fi, err := os.Stat(fname)
	fi2, err2 := os.Stat(s.dbName)
	if err == nil && err2 == nil && fi.ModTime().Before(fi2.ModTime()) {
		// build.ninja is older than db.
		sdb, err := s.StateDB(ctx)
		if err == nil {
			_ = sdb.db.Close()
			clog.Infof(ctx, "db is up-to-date %s=%v %s=%v", fname, fi.ModTime(), s.dbName, fi2.ModTime())
			return nil
		}
		clog.Warningf(ctx, "db is broken? %v", err)
	}
	err = os.Remove(s.dbName)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	started := time.Now()
	db, err := sql.Open("sqlite", s.dbName)
	if err != nil {
		return err
	}
	defer func() {
		err := db.Close()
		if finalErr == nil && err != nil {
			finalErr = err
		}
		clog.Infof(ctx, "save state in %s: %v", time.Since(started), err)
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
	return tx.Commit()
}

func stmtClose(stmt *sql.Stmt, errp *error) {
	err := stmt.Close()
	if *errp == nil {
		*errp = err
	}
}

func (s *State) saveBindingEnvs(ctx context.Context, tx *sql.Tx) (finalErr error) {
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

func (s *StateDB) loadBindingEnv(ctx context.Context, env bindingID) error {
	if s.state.bindings[env].bindings != nil {
		return nil
	}
	row := s.db.QueryRow(`SELECT parent FROM bindingEnvs WHERE id = ?;`, env)
	var parent int
	err := row.Scan(&parent)
	if err != nil {
		return fmt.Errorf("failed to find bindingEnvs[%d]: %w", env, err)
	}
	s.state.bindings[env].parent = bindingID(parent)
	s.state.bindings[env].bindings = make(map[string]string)
	rows, err := s.db.Query(`SELECT key, value FROM bindings WHERE id = ?;`, env)
	if err != nil {
		return fmt.Errorf("failed to get bindings for %d: %w", env, err)
	}
	for rows.Next() {
		var key, value string
		err = rows.Scan(&key, &value)
		if err != nil {
			return fmt.Errorf("failed to scan bindings for %d: %w", env, err)
		}
		s.state.bindings[env].bindings[key] = value
	}
	err = rows.Close()
	if err != nil {
		return fmt.Errorf("failed to load bindingsEnv[%d]: %w", env, err)
	}
	return nil
}

func (s *StateDB) loadBindingEnvs(ctx context.Context) error {
	rows, err := s.db.Query(`SELECT id, parent FROM bindingEnvs;`)
	if err != nil {
		return fmt.Errorf("failed to load bindingEnvs: %w", err)
	}
	for rows.Next() {
		var id, parent int
		err = rows.Scan(&id, &parent)
		if err != nil {
			return fmt.Errorf("failed to scan bindingEnvs: %w", err)
		}
		s.state.bindings[id].parent = bindingID(parent)
		s.state.bindings[id].bindings = make(map[string]string)
	}
	err = rows.Close()
	if err != nil {
		return fmt.Errorf("failed to load bindingEnvs: %w", err)
	}

	rows, err = s.db.Query(`SELECT id, key, value FROM bindings;`)
	if err != nil {
		return fmt.Errorf("failed to load bindings: %w", err)
	}
	for rows.Next() {
		var id int
		var key, value string
		err = rows.Scan(&id, &key, &value)
		if err != nil {
			return fmt.Errorf("failed to scan bindings: %w", err)
		}
		s.state.bindings[id].bindings[key] = value
	}
	err = rows.Close()
	if err != nil {
		return fmt.Errorf("failed to load bindings: %w", err)
	}
	return nil
}

func (s *State) saveNodes(ctx context.Context, tx *sql.Tx) (finalErr error) {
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

func (s *State) setNode(path string, nid NodeID, inEdge EdgeID, outs string) error {
	s.nodes[nid].path = path
	s.nodes[nid].inEdge = inEdge
	var outEdges []int
	err := json.Unmarshal([]byte(outs), &outEdges)
	if err != nil {
		return fmt.Errorf("failed to parse outs %q of %s: %w", outs, path, err)
	}
	s.nodes[nid].outs = make([]EdgeID, 0, len(outEdges))
	for _, o := range outEdges {
		s.nodes[nid].outs = append(s.nodes[nid].outs, EdgeID(o))
	}
	s.paths[path] = nid
	return nil
}

func (s *StateDB) loadPath(ctx context.Context, path string) error {
	n, ok := s.state.paths[path]
	if ok {
		return nil
	}
	if s.state.nodes[n].path != "" {
		return nil
	}
	row := s.db.QueryRow(`SELECT node, inEdge, outs FROM nodes WHERE path = ?;`, path)
	var nid, inEdge int
	var outs string
	err := row.Scan(&nid, &inEdge, &outs)
	if err != nil {
		return fmt.Errorf("failed to find node for %s: %w", path, err)
	}
	err = s.state.setNode(path, NodeID(nid), EdgeID(inEdge), outs)
	if err != nil {
		return fmt.Errorf("failed to set node for %s: %w", path, err)
	}
	return nil
}

func (s *StateDB) loadNode(ctx context.Context, nid NodeID) error {
	if s.state.nodes[nid].path != "" {
		return nil
	}
	row := s.db.QueryRow(`SELECT path, inEdge, outs FROM nodes WHERE node = ?;`, nid)
	var path, outs string
	var inEdge int
	err := row.Scan(&path, &inEdge, &outs)
	if err != nil {
		return fmt.Errorf("failed to find node for %d: %w", nid, err)
	}
	err = s.state.setNode(path, nid, EdgeID(inEdge), outs)
	if err != nil {
		return fmt.Errorf("failed to set node for %d: %w", nid, err)
	}
	return nil
}

func (s *StateDB) loadNodes(ctx context.Context) error {
	rows, err := s.db.Query(`SELECT path, node, inEdge, outs FROM nodes;`)
	if err != nil {
		return fmt.Errorf("failed to load nodes: %w", err)
	}
	for rows.Next() {
		var path string
		var node, inEdge int
		var outs string
		err = rows.Scan(&path, &node, &inEdge, &outs)
		if err != nil {
			return fmt.Errorf("failed to scan nodes: %w", err)
		}
		err = s.state.setNode(path, NodeID(node), EdgeID(inEdge), outs)
		if err != nil {
			return fmt.Errorf("failed to set node for %s: %w", path, err)
		}
	}
	err = rows.Close()
	if err != nil {
		return fmt.Errorf("failed to load nodes: %w", err)
	}
	return nil
}

func (s *State) saveDefaults(ctx context.Context, tx *sql.Tx) (finalErr error) {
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

func loadDefaults(db *sql.DB, state *State) error {
	rows, err := db.Query(`SELECT node FROM defaults ORDER BY idx;`)
	if err != nil {
		return fmt.Errorf("failed to query defaults: %w", err)
	}
	for rows.Next() {
		var node int
		err = rows.Scan(&node)
		if err != nil {
			return fmt.Errorf("failed to scan defaults: %w", err)
		}
		state.defaults = append(state.defaults, NodeID(node))
	}
	err = rows.Close()
	if err != nil {
		return fmt.Errorf("failed to close defaults: %w", err)
	}
	return nil
}

func (s *State) saveRules(ctx context.Context, tx *sql.Tx) (finalErr error) {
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

func (s *StateDB) loadRule(ctx context.Context, rule ruleID) error {
	if s.state.rules[rule].name != "" {
		return nil
	}
	row := s.db.QueryRow(`SELECT name FROM rules WHERE id = ?;`, rule)
	var name string
	err := row.Scan(&name)
	if err != nil {
		return fmt.Errorf("failed to load rule %d: %w", rule, err)
	}
	s.state.rules[rule].name = name
	s.state.rules[rule].bindings = make(map[string]EvalString)
	rows, err := s.db.Query(`SELECT key, value FROM ruleBindings WHERE rule = ?;`, rule)
	if err != nil {
		return fmt.Errorf("failed to load rule binding #%d %s: %w", rule, name, err)
	}
	for rows.Next() {
		var key, value string
		err := rows.Scan(&key, &value)
		if err != nil {
			return fmt.Errorf("failed to scan rule binding #%d %s: %w", rule, name, err)
		}
		v, err := parseEvalString(value)
		if err != nil {
			return fmt.Errorf("failed to parse eval string #%d %s.%s=%q: %w", rule, name, key, value, err)
		}
		s.state.rules[rule].bindings[key] = v
	}
	err = rows.Close()
	if err != nil {
		return fmt.Errorf("failed to load rule #%d %s: %w", rule, name, err)
	}
	return nil
}

func (s *StateDB) loadRules(ctx context.Context) error {
	rows, err := s.db.Query(`SELECT id, name FROM rules;`)
	if err != nil {
		return fmt.Errorf("failed to load rules: %w", err)
	}
	for rows.Next() {
		var id int
		var name string
		err = rows.Scan(&id, &name)
		if err != nil {
			return fmt.Errorf("failed to scan rules: %w", err)
		}
		s.state.rules[id].name = name
		s.state.rules[id].bindings = make(map[string]EvalString)
	}
	err = rows.Close()
	if err != nil {
		return fmt.Errorf("failed to load rules: %w", err)
	}

	rows, err = s.db.Query(`SELECT rule, key, value FROM ruleBindings;`)
	if err != nil {
		return fmt.Errorf("failed to load ruleBindings: %w", err)
	}
	for rows.Next() {
		var rule int
		var key, value string
		err = rows.Scan(&rule, &key, &value)
		if err != nil {
			return fmt.Errorf("failed to scan ruleBindings: %w", err)
		}
		v, err := parseEvalString(value)
		if err != nil {
			return fmt.Errorf("failed to parse eval string #%d %s=%q: %w", rule, key, value, err)
		}
		s.state.rules[rule].bindings[key] = v
	}
	err = rows.Close()
	if err != nil {
		return fmt.Errorf("failed to load rulesBindings: %w", err)
	}
	return nil
}

func (s *State) savePools(ctx context.Context, tx *sql.Tx) (finalErr error) {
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

func (s *StateDB) loadPool(ctx context.Context, pool poolID) error {
	switch pool {
	case defaultPoolID, consolePoolID:
		return nil
	}
	if s.state.pools[pool].name != "" {
		return nil
	}
	row := s.db.QueryRow(`SELECT name, depth FROM pools WHERE id = ?;`, pool)
	var name string
	var depth int
	err := row.Scan(&name, &depth)
	if err != nil {
		return fmt.Errorf("failed to load pool %d: %w", pool, err)
	}
	s.state.pools[pool].name = name
	s.state.pools[pool].depth = depth
	return nil
}

func (s *StateDB) loadPools(ctx context.Context) error {
	rows, err := s.db.Query(`SELECT id, name, depth FROM pools;`)
	if err != nil {
		return fmt.Errorf("failed to load pools: %w", err)
	}
	for rows.Next() {
		var pid, depth int
		var name string
		err = rows.Scan(&pid, &name, &depth)
		if err != nil {
			return fmt.Errorf("failed to scan pools: %w", err)
		}
		s.state.pools[pid].name = name
		s.state.pools[pid].depth = depth
	}
	err = rows.Close()
	if err != nil {
		return fmt.Errorf("failed to load pools: %w", err)
	}
	return nil
}

func (s *State) saveEdges(ctx context.Context, tx *sql.Tx) (finalErr error) {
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

func (s *State) setEdge(eid EdgeID, rule ruleID, pool poolID, env bindingID, inputs, outputs string, implicitDeps, orderOnlyDeps, implicitOuts int) error {
	toNodes := func(kind, s string) ([]NodeID, error) {
		var v []int
		err := json.Unmarshal([]byte(s), &v)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal edge #%d %s %q: %w", eid, kind, s, err)
		}
		nodes := make([]NodeID, 0, len(v))
		for _, i := range v {
			nodes = append(nodes, NodeID(i))
		}
		return nodes, nil
	}
	inputNodes, err := toNodes("inputs", inputs)
	if err != nil {
		return err
	}
	outputNodes, err := toNodes("outputs", outputs)
	if err != nil {
		return err
	}
	e := &s.edges[eid]
	e.rule = rule
	e.pool = pool
	e.env = env
	e.inputs = inputNodes
	e.outputs = outputNodes
	e.implicitDeps = implicitDeps
	e.orderOnlyDeps = orderOnlyDeps
	e.implicitOuts = implicitOuts
	return nil
}

func (s *StateDB) loadEdge(ctx context.Context, eid EdgeID) error {
	if len(s.state.edges[eid].inputs) > 0 || len(s.state.edges[eid].outputs) > 0 {
		return nil
	}
	row := s.db.QueryRow(`SELECT rule, pool, env, inputs, outputs, implicitDeps, orderOnlyDeps, implicitOuts FROM edges WHERE id = ?;`, eid)
	var rule, pool, env int
	var inputs, outputs string
	var implicitDeps, orderOnlyDeps, implicitOuts int
	err := row.Scan(&rule, &pool, &env, &inputs, &outputs, &implicitDeps, &orderOnlyDeps, &implicitOuts)
	if err != nil {
		return fmt.Errorf("failed to load edge #%d: %w", eid, err)
	}
	err = s.state.setEdge(eid, ruleID(rule), poolID(pool), bindingID(env), inputs, outputs, implicitDeps, orderOnlyDeps, implicitOuts)
	if err != nil {
		return fmt.Errorf("failed to set edge #%d: %w", eid, err)
	}
	return nil
}

func (s *StateDB) loadEdges(ctx context.Context) error {
	rows, err := s.db.Query(`SELECT id, rule, pool, env, inputs, outputs, implicitDeps, orderOnlyDeps, implicitOuts FROM edges;`)
	if err != nil {
		return fmt.Errorf("failed to load edges: %w", err)
	}
	for rows.Next() {
		var id, rule, pool, env int
		var inputs, outputs string
		var implicitDeps, orderOnlyDeps, implicitOuts int
		err = rows.Scan(&id, &rule, &pool, &env, &inputs, &outputs, &implicitDeps, &orderOnlyDeps, &implicitOuts)
		if err != nil {
			return fmt.Errorf("failed to scan edges: %w", err)
		}
		err = s.state.setEdge(EdgeID(id), ruleID(rule), poolID(pool), bindingID(env), inputs, outputs, implicitDeps, orderOnlyDeps, implicitOuts)
		if err != nil {
			return fmt.Errorf("failed to set edge: %w", err)
		}
	}
	err = rows.Close()
	if err != nil {
		return fmt.Errorf("failed to load edges: %w", err)
	}
	return nil
}

func (s *State) getBindingEnv(env bindingID) *BindingEnv {
	return &BindingEnv{
		id:    env,
		state: s,
	}
}

func (s *State) lookupBindingEnv(env bindingID) *bindingEnv {
	return &s.bindings[env]
}

// LookupNode returns a node.
func (s *State) LookupNode(path string) (NodeID, bool) {
	n, ok := s.paths[path]
	return n, ok
}

func (s *StateDB) LookupNode(ctx context.Context, path string) (NodeID, error) {
	err := s.loadPath(ctx, path)
	if err != nil {
		return 0, err
	}
	n, ok := s.state.paths[path]
	if !ok {
		return n, fs.ErrNotExist
	}
	return n, nil
}

func (s *State) Node(node NodeID) *Node {
	return &s.nodes[node]
}

func (s *StateDB) Node(ctx context.Context, node NodeID) (*Node, error) {
	err := s.loadNode(ctx, node)
	if err != nil {
		return nil, err
	}
	return &s.state.nodes[node], nil
}

// DefaultNodes returns default nodes.
func (s *State) DefaultNodes() ([]NodeID, error) {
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
	e := &s.edges[edge]
	return &Edge{edge: e, state: s}
}

func (s *StateDB) Edge(ctx context.Context, edge EdgeID) (*Edge, error) {
	err := s.loadEdge(ctx, edge)
	if err != nil {
		return nil, err
	}
	e := &s.state.edges[edge]
	err = s.loadRule(ctx, e.rule)
	if err != nil {
		return nil, err
	}
	err = s.loadPool(ctx, e.pool)
	if err != nil {
		return nil, err
	}
	for env := e.env; env != rootBindingID; {
		err = s.loadBindingEnv(ctx, env)
		if err != nil {
			return nil, err
		}
		env = s.state.bindings[env].parent
	}
	return &Edge{edge: e, state: s.state}, nil
}

func (s *State) getRule(rule ruleID) *rule {
	return &s.rules[rule]
}

func (s *State) getPool(pool poolID) *pool {
	return &s.pools[pool]
}

// PoolDepths returns a map of pools
func (s *State) PoolDepths() map[string]int {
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
