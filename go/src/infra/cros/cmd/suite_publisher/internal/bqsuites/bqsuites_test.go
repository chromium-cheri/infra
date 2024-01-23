// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package bqsuites

import (
	"testing"

	"cloud.google.com/go/bigquery"
	"github.com/google/go-cmp/cmp"
	"go.chromium.org/chromiumos/config/go/test/api"
)

var exampleSuite *api.Suite = &api.Suite{
	Id: &api.Suite_Id{Value: "example_suite"},
	Metadata: &api.Metadata{
		Owners: []*api.Contact{
			{Email: "example@chromium.org"},
			{Email: "example2@chromium.org"},
		},
		Criteria:     &api.Criteria{Value: "This is an example suite"},
		BugComponent: &api.BugComponent{Value: "b:123456"},
	},
	Tests: []*api.TestCase_Id{
		{Value: "example_test_0"},
		{Value: "example_test_1"},
		{Value: "example_test_2"},
	},
}

var exampleSuiteSet *api.SuiteSet = &api.SuiteSet{
	Id: &api.SuiteSet_Id{Value: "example_suite_set"},
	Metadata: &api.Metadata{
		Owners: []*api.Contact{
			{Email: "example@chromium.org"},
			{Email: "example2@chromium.org"},
		},
		Criteria:     &api.Criteria{Value: "This is an example suite set"},
		BugComponent: &api.BugComponent{Value: "b:123456"},
	},
	Suites: []*api.Suite_Id{
		{Value: "example_suite"},
	},
	SuiteSets: []*api.SuiteSet_Id{
		{Value: "example_suite_set_b"},
	},
}

func TestNewSuite(t *testing.T) {
	s := NewSuite(exampleSuite)
	if s == nil {
		t.Errorf("NewSuite() returned nil")
	}
	if s.Id() != "example_suite" {
		t.Errorf("NewSuite() Suite ID got: %q want %q", s.Id(), "example_suite")
	}
	if s.Type() != SuiteType {
		t.Errorf("NewSuite() Suite Type got: %q want %q", s.Type(), SuiteType)
	}
	suite, err := s.Suite()
	if err != nil {
		t.Errorf("s.Suite() returned unexpected error: %v", err)
	}
	if suite == nil {
		t.Errorf("s.Suite() returned nil")
	}
	if suiteSet, err := s.SuiteSet(); err == nil || suiteSet != nil {
		t.Errorf("s.SuiteSet() expect error and nil suite, got: %v, %v", err, suiteSet)
	}
}

func TestNewSuiteSet(t *testing.T) {
	s := NewSuiteSet(exampleSuiteSet)
	if s == nil {
		t.Errorf("NewSuiteSet() returned nil")
	}
	if s.Id() != "example_suite_set" {
		t.Errorf("NewSuiteSet() SuiteSet ID got: %q want %q", s.Id(), "example_suite")
	}
	if s.Type() != SuiteSetType {
		t.Errorf("NewSuiteSet() SuiteSet Type got: %q want %q", s.Type(), SuiteSetType)
	}
	suiteSet, err := s.SuiteSet()
	if err != nil {
		t.Errorf("s.SuiteSet() returned unexpected error: %v", err)
	}
	if suiteSet == nil {
		t.Errorf("s.SuiteSet() returned nil")
	}
	if suite, err := s.Suite(); err == nil || suite != nil {
		t.Errorf("s.Suite() expect error and nil suite, got: %v, %v", err, suite)
	}
}

func TestSave(t *testing.T) {
	const wantBuildTarget = "example_build_target"
	const wantCrosVersion = "15775.0.0"
	const wantCrosMilestone = "123"

	type wantInfo struct {
		values   map[string]bigquery.Value
		dedupeID string
		err      error
	}

	for _, tc := range []struct {
		publishInfo *PublishInfo
		want        wantInfo
	}{
		{
			publishInfo: &PublishInfo{
				Suite:         NewSuite(exampleSuite),
				BuildTarget:   "example_build_target",
				CrosVersion:   "15755.0.0",
				CrosMilestone: "123",
			},
			want: wantInfo{
				values: map[string]bigquery.Value{
					"build_target":   "example_build_target",
					"cros_version":   "15755.0.0",
					"cros_milestone": "123",
					"id":             "example_suite",
					"bug_component":  "b:123456",
					"criteria":       "This is an example suite",
					"owners":         []string{"example@chromium.org", "example2@chromium.org"},
					"test_ids":       []string{"example_test_0", "example_test_1", "example_test_2"},
				},
				dedupeID: "example_suite.example_build_target.15755.0.0",
				err:      nil,
			},
		},
		{
			publishInfo: &PublishInfo{
				Suite:         NewSuiteSet(exampleSuiteSet),
				BuildTarget:   "example_build_target_2",
				CrosVersion:   "15754.0.0",
				CrosMilestone: "122",
			},
			want: wantInfo{
				values: map[string]bigquery.Value{
					"build_target":   "example_build_target_2",
					"cros_version":   "15754.0.0",
					"cros_milestone": "122",
					"id":             "example_suite_set",
					"bug_component":  "b:123456",
					"criteria":       "This is an example suite set",
					"owners":         []string{"example@chromium.org", "example2@chromium.org"},
					"suites":         []string{"example_suite"},
					"suite_sets":     []string{"example_suite_set_b"},
				},
				dedupeID: "example_suite_set.example_build_target_2.15754.0.0",
				err:      nil,
			},
		},
		{
			publishInfo: &PublishInfo{
				Suite:         NewSuiteSet(exampleSuiteSet),
				BuildTarget:   "example_build_target_2",
				CrosVersion:   "15754.0.0",
				CrosMilestone: "122",
			},
			want: wantInfo{
				values: map[string]bigquery.Value{
					"build_target":   "example_build_target_2",
					"cros_version":   "15754.0.0",
					"cros_milestone": "122",
					"id":             "example_suite_set",
					"bug_component":  "b:123456",
					"criteria":       "This is an example suite set",
					"owners":         []string{"example@chromium.org", "example2@chromium.org"},
					"suites":         []string{"example_suite"},
					"suite_sets":     []string{"example_suite_set_b"},
				},
				dedupeID: "example_suite_set.example_build_target_2.15754.0.0",
				err:      nil,
			},
		},
	} {
		t.Run(tc.publishInfo.Suite.Id(), func(t *testing.T) {
			gotValues, gotDedupeID, err := tc.publishInfo.Save()
			if err != tc.want.err {
				t.Errorf("Save() got error: %v, want: %v", err, tc.want.err)
			}
			if gotDedupeID != tc.want.dedupeID {
				t.Errorf("Save() got dedupeID: %q, want: %q", gotDedupeID, tc.want.dedupeID)
			}
			if diff := cmp.Diff(gotValues, tc.want.values); diff != "" {
				t.Errorf("Save() got values mismatch (-got +want):\n%s", diff)
			}
		})
	}
}
