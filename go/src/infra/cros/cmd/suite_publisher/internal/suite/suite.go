// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package suite

import (
	"fmt"

	"go.chromium.org/chromiumos/config/go/test/api"
)

// CentralizedSuite is an interface that allows generic
// access to the fields of a Suite.
type Suite struct {
	suite *api.Suite
}

// Suite returns the underlying Suite object
func (s *Suite) Suite() (*api.Suite, error) {
	return s.suite, nil
}

// SuiteSet returns an error since this is not a SuiteSet.
func (s *Suite) SuiteSet() (*api.SuiteSet, error) {
	return nil, fmt.Errorf("this is not a SuiteSet")
}

// Metadata returns the metadata for a Suite.
func (s *Suite) Metadata() *api.Metadata {
	return s.suite.GetMetadata()
}

// ID returns the id of the Suite, if the struct does not
// hold a Suite it returns an empty string.
func (s *Suite) ID() string {
	return s.suite.GetId().GetValue()
}

// Type returns whether the CentralizedSuite holds a Suite.
func (*Suite) Type() CentralizedSuiteType {
	return SuiteType
}

func NewSuite(suite *api.Suite) *Suite {
	return &Suite{suite: suite}
}
