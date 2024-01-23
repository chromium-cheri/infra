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

	"infra/cros/cmd/suite_publisher/internal/suite"

	"go.chromium.org/chromiumos/config/go/test/api"
)

// PublishInfo is the information needed to publish a Suite or SuiteSet
// to BigQuery.
type PublishInfo struct {
	Suite         suite.CentralizedSuite
	BuildTarget   string
	CrosMilestone string
	CrosVersion   string
}

// PublishSuite publishes a suite to BigQuery using the provided inserter.
func PublishSuite(ctx context.Context, inserter *bigquery.Inserter, suite *PublishInfo) error {
	return inserter.Put(ctx, suite)
}

// Save implements the ValueSaver interface so that write operations can write
// from a PublishInfo struct to the database.
func (p *PublishInfo) Save() (map[string]bigquery.Value, string, error) {

	ret := map[string]bigquery.Value{
		"id":             p.Suite.ID(),
		"cros_milestone": p.CrosMilestone,
		"cros_version":   p.CrosVersion,
		"build_target":   p.BuildTarget,
	}
	if err := saveMetadata(p.Suite.Metadata(), ret); err != nil {
		return nil, "", err
	}
	switch p.Suite.Type() {
	case suite.SuiteType:
		s, err := p.Suite.Suite()
		if err != nil {
			return nil, "", err
		}
		tests := []string{}
		for _, test := range s.GetTests() {
			tests = append(tests, test.GetValue())
		}
		ret["test_ids"] = tests
	case suite.SuiteSetType:
		ss, err := p.Suite.SuiteSet()
		if err != nil {
			return nil, "", err
		}
		suites := []string{}
		for _, s := range ss.GetSuites() {
			suites = append(suites, s.GetValue())
		}
		ret["suites"] = suites
		suiteSets := []string{}
		for _, s := range ss.GetSuiteSets() {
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
