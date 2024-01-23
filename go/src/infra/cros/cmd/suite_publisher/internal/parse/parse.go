// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package parse implements parsing of proto files for Centralized Suites and SuiteSets
package parse

import (
	"os"

	"google.golang.org/protobuf/proto"

	"go.chromium.org/chromiumos/config/go/test/api"

	"infra/cros/cmd/suite_publisher/internal/bqsuites"
)

// ReadSuitesAndSuiteSets reads the proto files and returns a map of
// bqusuites.CentralizedSuite where key is the ID of the uite or SuiteSet
// and value is the suite/SuiteSet with metadata populated.
func ReadSuitesAndSuiteSets(suiteProtoPath, suiteSetProtoPath string) (map[string]*bqsuites.CentralizedSuite, error) {
	// read proto files
	suites, err := readSuite(suiteProtoPath)
	if err != nil {
		return nil, err
	}
	suiteSets, err := readSuiteSet(suiteSetProtoPath)
	if err != nil {
		return nil, err
	}
	ret := make(map[string]*bqsuites.CentralizedSuite)
	for _, suite := range suites.GetSuites() {
		s := bqsuites.NewSuite(suite)
		ret[s.ID()] = s
	}
	for _, suiteSet := range suiteSets.GetSuiteSets() {
		s := bqsuites.NewSuiteSet(suiteSet)
		ret[s.ID()] = s
	}
	return ret, nil
}

func readSuite(path string) (*api.SuiteList, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	suiteList := &api.SuiteList{}
	if err := proto.Unmarshal(data, suiteList); err != nil {
		return nil, err
	}

	return suiteList, nil
}

func readSuiteSet(path string) (*api.SuiteSetList, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// decode the protobuf file
	suiteSetList := &api.SuiteSetList{}
	if err := proto.Unmarshal(data, suiteSetList); err != nil {
		return nil, err
	}

	return suiteSetList, nil
}
