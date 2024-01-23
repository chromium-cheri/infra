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
type SuiteSet struct {
	suiteSet *api.SuiteSet
}

// Suite returns an error since this is not a Suite.
func (s *SuiteSet) Suite() (*api.Suite, error) {
	return nil, fmt.Errorf("this is not a Suite")
}

// SuiteSet returns the underlying SuiteSet object.
func (s *SuiteSet) SuiteSet() (*api.SuiteSet, error) {
	return s.suiteSet, nil
}

// Metadata returns the metadata for a Suite.
func (s *SuiteSet) Metadata() *api.Metadata {
	return s.suiteSet.GetMetadata()
}

// ID returns the id of the Suite, if the struct does not
// hold a Suite it returns an empty string.
func (s *SuiteSet) ID() string {
	return s.suiteSet.GetId().GetValue()
}

// Type returns whether the CentralizedSuite holds a Suite or SuiteSet.
func (*SuiteSet) Type() CentralizedSuiteType {
	return SuiteSetType
}

func NewSuiteSet(suiteSet *api.SuiteSet) *SuiteSet {
	return &SuiteSet{suiteSet: suiteSet}
}
