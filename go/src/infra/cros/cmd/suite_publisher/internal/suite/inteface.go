// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package suite defines interfaces for abstracting the fields of a Suite or SuiteSet.
package suite

import (
	"go.chromium.org/chromiumos/config/go/test/api"
)

// CentralizedSuiteType is an enum for the type of a CentralizedSuite.
type CentralizedSuiteType string

const (
	SuiteType    CentralizedSuiteType = "Suite"
	SuiteSetType CentralizedSuiteType = "SuiteSet"
)

// CentralizedSuite is an interface that allows generic
// access to the fields of a Suite or SuiteSet.
type CentralizedSuite interface {
	// Suite returns the Suite if the interface holds a Suite otherwise
	// returns an error.
	Suite() (*api.Suite, error)

	// SuiteSet returns the SuiteSet if the interface holds a SuiteSet otherwise
	// returns an error.
	SuiteSet() (*api.SuiteSet, error)

	// Metadata returns the metadata for a Suite or SuiteSet.
	Metadata() *api.Metadata

	// ID returns the id of the Suite or SuiteSet, if the struct does not
	// hold a Suite or SuiteSet it returns an empty string.
	ID() string

	// Type returns whether the CentralizedSuite holds a Suite or SuiteSet.
	Type() CentralizedSuiteType
}
