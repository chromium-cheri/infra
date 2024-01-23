// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package bqsuites provides a common interface for publishing
// Suites and SuiteSets to BigQuery.
package bqsuites

import (
	"context"
	"fmt"

	"cloud.google.com/go/bigquery"

	"go.chromium.org/chromiumos/config/go/test/api"
)

// CentralizedSuite is a wrapper around a Suite or SuiteSet that
// stores the data and provides a common interface that is used
// to publish to BigQuery.
type CentralizedSuite struct {
	suite    *api.Suite
	suiteSet *api.SuiteSet
}

type CentralizedSuiteType string

const (
	SuiteType    CentralizedSuiteType = "Suite"
	SuiteSetType CentralizedSuiteType = "SuiteSet"
)

// PublishInfo is the information needed to publish a Suite or SuiteSet
// to BigQuery.
type PublishInfo struct {
	Suite         *CentralizedSuite
	BuildTarget   string
	CrosMilestone string
	CrosVersion   string
}

// Suite returns the Suite if the struct holds a Suite otherwise
// returns an error.
func (c *CentralizedSuite) Suite() (*api.Suite, error) {
	if c.suite == nil {
		return nil, fmt.Errorf("no Suite found")
	}
	return c.suite, nil
}

// SuiteSet returns the SuiteSet if the struct holds a SuiteSet otherwise
// returns an error.
func (c *CentralizedSuite) SuiteSet() (*api.SuiteSet, error) {
	if c.suiteSet == nil {
		return nil, fmt.Errorf("no SuiteSet found")
	}
	return c.suiteSet, nil
}

// ID returns the id of the Suite or SuiteSet, if the struct does not
// hold a Suite or SuiteSet it returns an empty string.
func (c *CentralizedSuite) ID() string {
	if suite, err := c.Suite(); err == nil {
		return suite.GetId().GetValue()
	}
	if suiteSet, err := c.SuiteSet(); err == nil {
		return suiteSet.GetId().GetValue()
	}
	return ""
}

// Type returns whether the CentralizedSuite holds a Suite or SuiteSet.
func (c *CentralizedSuite) Type() CentralizedSuiteType {
	if _, err := c.Suite(); err == nil {
		return SuiteType
	}
	if _, err := c.SuiteSet(); err == nil {
		return SuiteSetType
	}
	return ""
}

// NewSuite returns a CentralizedSuite that holds a Suite.
func NewSuite(suite *api.Suite) *CentralizedSuite {
	return &CentralizedSuite{suite: suite}
}

// NewSuiteSet returns a CentralizedSuite that holds a SuiteSet.
func NewSuiteSet(suiteSet *api.SuiteSet) *CentralizedSuite {
	return &CentralizedSuite{suiteSet: suiteSet}
}

// PublishSuite publishes a suite to BigQuery using the provided inserter.
func PublishSuite(ctx context.Context, inserter *bigquery.Inserter, suite *PublishInfo) error {
	return inserter.Put(ctx, suite)
}

// Save implement the ValueSaver interface so that write operations can write
// from a Requirements struct to the database.
func (p *PublishInfo) Save() (map[string]bigquery.Value, string, error) {

	ret := map[string]bigquery.Value{
		"id":             p.Suite.ID(),
		"cros_milestone": p.CrosMilestone,
		"cros_version":   p.CrosVersion,
		"build_target":   p.BuildTarget,
	}
	if suite, err := p.Suite.Suite(); err == nil {
		if err := saveMetadata(suite.GetMetadata(), ret); err != nil {
			return nil, "", err
		}
		tests := []string{}
		for _, test := range suite.GetTests() {
			tests = append(tests, test.GetValue())
		}
		ret["test_ids"] = tests
	}
	if suiteSet, err := p.Suite.SuiteSet(); err == nil {
		if err := saveMetadata(suiteSet.GetMetadata(), ret); err != nil {
			return nil, "", err
		}
		suites := []string{}
		for _, s := range suiteSet.GetSuites() {
			suites = append(suites, s.GetValue())
		}
		ret["suites"] = suites
		suiteSets := []string{}
		for _, s := range suiteSet.GetSuiteSets() {
			suiteSets = append(suiteSets, s.GetValue())
		}
		ret["suite_sets"] = suiteSets
	}
	dedupeID := fmt.Sprintf("%s.%s.%s", ret["id"], ret["build_target"], ret["cros_version"])
	return ret, dedupeID, nil
}

func saveMetadata(metadata *api.Metadata, v map[string]bigquery.Value) error {
	if metadata == nil {
		return fmt.Errorf("expected non-nil metadata")
	}
	owners := []string{}
	for _, owner := range metadata.GetOwners() {
		owners = append(owners, owner.GetEmail())
	}
	v["owners"] = owners
	v["criteria"] = metadata.GetCriteria().GetValue()
	v["bug_component"] = metadata.GetBugComponent().GetValue()
	return nil
}
