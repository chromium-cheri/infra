// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package suite

// SuiteClosure holds the information for a row in the closure table
// this is used to publish SuiteSet relationships and allow quick
// easy lookup.
type SuiteClosure struct {
	ID    string
	Child string
	Depth int
}

// Closures takes in map of all known Suites/SuiteSets and generates closure
// relationships to be uploaded to database for efficient queries, only generates
// for a single suite identified by id.
func Closures(suites map[string]CentralizedSuite, id string) []*SuiteClosure {
	var closures []*SuiteClosure
	s := suites[id]
	closures = append(closures, &SuiteClosure{
		ID:    s.ID(),
		Child: s.ID(),
		Depth: 0,
	})
	return append(closures, suiteSetClosures(suites, s.ID(), s.ID(), 1)...)
}

// suiteSetClosures recursively generates relationships between SuiteSets/Suites
// which can be appended to the closure list, this assumes there are no cycles in a SuiteSet
func suiteSetClosures(suites map[string]CentralizedSuite, parent, suiteSetID string, depth int) []*SuiteClosure {
	var closures []*SuiteClosure
	for _, suiteID := range suites[suiteSetID].Suites() {
		closures = append(closures, &SuiteClosure{
			ID:    parent,
			Child: suiteID,
			Depth: depth,
		})
	}
	for _, suiteSetID := range suites[suiteSetID].SuiteSets() {
		closures = append(closures, &SuiteClosure{
			ID:    parent,
			Child: suiteSetID,
			Depth: depth,
		})
	}
	for _, suiteSetID := range suites[suiteSetID].SuiteSets() {
		closures = append(closures, suiteSetClosures(suites, parent, suiteSetID, depth+1)...)
	}
	return closures
}
