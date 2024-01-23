// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package suite

import (
	"testing"

	"infra/cros/cmd/suite_publisher/internal/test"
)

func TestNewSuite(t *testing.T) {
	s := NewSuite(test.ExampleSuite())
	if s == nil {
		t.Errorf("NewSuite() returned nil")
	}
	if s.ID() != "example_suite" {
		t.Errorf("NewSuite() Suite ID got: %q want %q", s.ID(), "example_suite")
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
	if metadata := s.Metadata(); metadata == nil {
		t.Errorf("s.Metadata() returned nil")
	}
}
